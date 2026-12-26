package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type checkResult struct {
	Status                                 string
	Host, Fingerprint, Token, Path, ZH, EN string `json:",omitempty"`
}

type hostOffer struct {
	config        Config
	record, token string
	expires       time.Time
}

type setupSession struct {
	mu      sync.Mutex
	pending hostOffer
}

var trustMu sync.Mutex
var unknownHost = regexp.MustCompile(`(?m)^No (ED25519|ECDSA|RSA) host key is known for ([a-zA-Z0-9_.:\[\]-]+) and you have requested strict checking\.\r?$`)
var serverFingerprint = regexp.MustCompile(`(?m)^debug1: Server host key: ([a-z0-9-]+) (SHA256:[a-zA-Z0-9+/]{43})\r?$`)

// Only offer a key for an unknown host. Match the key seen by the strict SSH
// session, including its algorithm. A changed or revoked key never gets a prompt.
func scanTarget(log string) (string, string, string, string) {
	m := unknownHost.FindStringSubmatch(log)
	f := serverFingerprint.FindStringSubmatch(log)
	if m == nil || f == nil || strings.Contains(log, "Executing proxy command") || strings.Contains(log, "REMOTE HOST") || strings.Contains(log, "REVOKED") {
		return "", "", "", ""
	}
	host, port := m[2], "22"
	if strings.HasPrefix(host, "[") {
		var err error
		host, port, err = net.SplitHostPort(host)
		n, e := strconv.Atoi(port)
		if err != nil || e != nil || n < 1 || n > 65535 {
			return "", "", "", ""
		}
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:-]*$`).MatchString(host) {
		return "", "", "", ""
	}
	return host, port, m[2], strings.ToLower(m[1])
}

func verifiedRecord(log, scan string) (string, string) {
	_, _, target, _ := scanTarget(log)
	if target == "" {
		return "", ""
	}
	f := serverFingerprint.FindStringSubmatch(log)
	for _, line := range strings.Split(scan, "\n") {
		parts := strings.Fields(line)
		if len(parts) != 3 || parts[1] != f[1] {
			continue
		}
		b, err := base64.StdEncoding.DecodeString(parts[2])
		if err != nil {
			continue
		}
		sum := sha256.Sum256(b)
		if "SHA256:"+base64.RawStdEncoding.EncodeToString(sum[:]) == f[2] {
			return target + " " + parts[1] + " " + parts[2], f[2]
		}
	}
	return "", ""
}

func appendKnownHost(path, record string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return errors.New("not a regular file")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString("\n" + record + "\n")
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// Hold at most 64 KiB of diagnostics. Never return SSH stderr to the browser.
type diagnostic []byte

func (d *diagnostic) Write(p []byte) (int, error) {
	*d = append(*d, p[:min(len(p), 65536-len(*d))]...)
	return len(p), nil
}

func trial(ctx context.Context, c Config) (bool, string) {
	timeout := 21 * time.Second
	if c.Password {
		timeout = 85 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return false, ""
	}
	c.Port = l.Addr().(*net.TCPAddr).Port
	l.Close()
	args := append([]string{"-v", "-o", "FingerprintHash=sha256", "-o", "UpdateHostKeys=no"}, c.args()...)
	cmd := exec.CommandContext(ctx, tool("ssh"), args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cleanup, err := c.prepareSSH(ctx, cmd)
	if err != nil {
		return false, "missing"
	}
	defer cleanup()
	hide(cmd)
	var log diagnostic
	cmd.Stderr = &log
	cmd.WaitDelay = time.Second
	if cmd.Start() != nil {
		return false, "missing"
	}
	exited := make(chan struct{})
	go func() { cmd.Wait(); close(exited) }()
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-exited:
			return false, string(log)
		case <-ctx.Done():
			<-exited
			return false, "timeout"
		case <-tick.C:
			if socksReady(ctx, c.addr()) {
				cancel()
				<-exited
				return strings.Contains(string(log), "Authenticated to ") || strings.Contains(string(log), "Authentication succeeded"), string(log)
			}
		}
	}
}

func (s *setupSession) check(ctx context.Context, c Config, token string) checkResult {
	prior := s.pending
	s.pending = hostOffer{}
	if token != "" && (prior.token != token || prior.config != c || !time.Now().Before(prior.expires)) {
		return checkResult{Status: "expired"}
	}
	if !trustMu.TryLock() {
		return checkResult{Status: "busy"}
	}
	defer trustMu.Unlock()
	if c.Password {
		c.session = &passwordSession{}
		defer c.session.clear()
	}
	ok, log := trial(ctx, c)
	if ok {
		return checkResult{Status: "ok"}
	}
	host, port, target, kind := scanTarget(log)
	if host != "" {
		cmd := exec.CommandContext(ctx, tool("ssh-keyscan"), "-T", "5", "-p", port, "-t", kind, host)
		hide(cmd)
		out, _ := cmd.Output()
		record, fp := verifiedRecord(log, string(out))
		if record == "" {
			return checkResult{Status: "manual"}
		}
		if token == "" {
			c.session = nil
			s.pending = hostOffer{c, record, rand.Text(), time.Now().Add(2 * time.Minute)}
			return checkResult{Status: "confirm", Host: target, Fingerprint: fp, Token: s.pending.token}
		}
		if record != prior.record {
			return checkResult{Status: "changed"}
		}
		if ctx.Err() != nil || !time.Now().Before(prior.expires) {
			return checkResult{Status: "expired"}
		}
		if appendKnownHost(filepath.Join(home, ".ssh", "known_hosts"), record) != nil {
			return checkResult{Status: "write"}
		}
		ok, log = trial(ctx, c)
		if ok {
			return checkResult{Status: "ok"}
		}
	}
	switch {
	case strings.Contains(log, "REMOTE HOST"), strings.Contains(log, "REVOKED"):
		return checkResult{Status: "changed"}
	case strings.Contains(log, "Host key verification failed"):
		return checkResult{Status: "manual"}
	case strings.Contains(log, "UNPROTECTED PRIVATE KEY FILE"):
		return checkResult{Status: "permissions"}
	case c.Password && strings.Contains(log, "Permission denied"):
		return checkResult{Status: "passwordDenied"}
	case strings.Contains(log, "Permission denied"), strings.Contains(log, "Load key"):
		return checkResult{Status: "auth"}
	case log == "missing":
		return checkResult{Status: "missing"}
	default:
		return checkResult{Status: "failed"}
	}
}

func (s *setupSession) serve(w http.ResponseWriter, r *http.Request, origin, action string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	if r.Method != "POST" || r.Header.Get("Origin") != origin {
		w.WriteHeader(403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if r.ParseForm() != nil {
		w.WriteHeader(400)
		return
	}
	send := func(result checkResult) { json.NewEncoder(w).Encode(result) }
	if !s.mu.TryLock() {
		send(checkResult{Status: "busy"})
		return
	}
	defer s.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	if action == "diagnose" || action == "repair" {
		port, _ := strconv.Atoi(r.PostFormValue("port"))
		json.NewEncoder(w).Encode(diagnose(port, action == "repair", r.PostFormValue("revision")))
		return
	}
	if action == "port" {
		json.NewEncoder(w).Encode(freePort(0))
		return
	}
	if action == "browse" {
		path, err := chooseKey(ctx)
		if err != nil {
			send(checkResult{Status: "picker"})
			return
		}
		send(checkResult{Status: "picked", Path: path})
		return
	}
	c, err := formConfig(r)
	if err != nil {
		send(checkResult{Status: "invalid", ZH: err.Error(), EN: english(err.Error())})
		return
	}
	send(s.check(ctx, c, r.PostFormValue("token")))
}
