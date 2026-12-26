package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

//go:embed PRIVACY.md
var privacyPolicy string

//go:embed privacy.html
var privacyTemplate string

const noticeVersion = "2.6.0"
const (
	ipOff    = "off"
	ipManual = "manual"
	ipAuto   = "auto"
)

type privacySettings struct {
	Version, Mode, Revision string
}

var privacy = privacySettings{Mode: ipOff} // protected by mu
func (s privacySettings) allowed() bool {
	return s.Version == noticeVersion && (s.Mode == ipManual || s.Mode == ipAuto)
}
func (s privacySettings) valid() bool {
	return s.allowed() || (s.Version == noticeVersion && s.Mode == ipOff)
}
func privacyPath() string { return filepath.Join(dir, "privacy.json") }
func readPrivacy() privacySettings {
	var s privacySettings
	data, err := os.ReadFile(privacyPath())
	if err != nil || json.Unmarshal(data, &s) != nil || !s.valid() || s.Revision == "" {
		return privacySettings{Mode: ipOff}
	}
	return s
}

func servePrivacy(w http.ResponseWriter, r *http.Request, origin string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	if r.Method != "POST" || r.Header.Get("Origin") != origin {
		w.WriteHeader(403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if r.ParseForm() != nil {
		w.WriteHeader(400)
		return
	}
	next := privacySettings{Version: noticeVersion, Mode: r.PostFormValue("mode"), Revision: rand.Text()}
	if !next.valid() {
		w.WriteHeader(400)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if r.PostFormValue("revision") != privacy.Revision {
		w.WriteHeader(409)
		return
	}
	data, _ := json.MarshalIndent(next, "", "  ")
	if write(privacyPath(), data) != nil {
		w.WriteHeader(500)
		return
	}
	previous := privacy.Mode
	privacy = next
	if current != nil && previous != next.Mode {
		if current.cancelProbe != nil {
			current.cancelProbe()
		}
		if current.online() > 0 {
			unverified()
		}
	}
	json.NewEncoder(w).Encode(next)
}

func unverified() {
	view.IP = "—"
	view.Status = "隧道就绪 · 未查询出口"
	view.Ready = true
	view.Color = 2
}

func check(p *pool)          { runProbe(p, false, probe) }
func checkAutomatic(p *pool) { runProbe(p, true, probe) }

func runProbe(p *pool, automatic bool, lookup func(context.Context, Config) (string, string)) {
	mu.Lock()
	if p == nil || current != p || p.checking || p.ctx.Err() != nil || p.online() == 0 {
		mu.Unlock()
		return
	}
	if !privacy.allowed() || (automatic && privacy.Mode != ipAuto) {
		if automatic {
			unverified()
		}
		mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(p.ctx)
	defer cancel()
	p.cancelProbe = cancel
	p.checking = true
	view.Status = "检测中"
	view.IP = "—"
	view.Color = 1
	view.Ready = false
	mu.Unlock()
	result, problem := lookup(ctx, p.cfg)
	mu.Lock()
	defer mu.Unlock()
	p.checking = false
	p.cancelProbe = nil
	if current != p || ctx.Err() != nil || p.online() == 0 {
		return
	}
	view.Ready = true
	if result == "" {
		view.Status = problem
		return
	}
	setExitResult(p, result)
}

// A self-contained PAC avoids an external file dependency in strict mode.
// Keep a versioned exact match so repairs never turn a strict rule into DIRECT.
func strictPrefs(port int) string {
	script := fmt.Sprintf(`function FindProxyForURL(url, host) {
 if (host === "localhost" || host === "127.0.0.1" || host === "::1" || host === "[::1]") return "DIRECT";
 return "SOCKS5 127.0.0.1:%d";
}`, port)
	uri := "data:application/x-ns-proxy-autoconfig;base64," + base64.StdEncoding.EncodeToString([]byte(script))
	return fmt.Sprintf("// Managed by FoxTunnel for Firefox · strict v1 %d\r\nuser_pref(\"network.proxy.autoconfig_url\", %q);\r\nuser_pref(\"network.proxy.failover_timeout\", 0);\r\nuser_pref(\"network.proxy.socks_remote_dns\", true);\r\nuser_pref(\"network.proxy.type\", 2);\r\n", port, uri)
}

func strictPort(data string) int {
	if !strings.HasPrefix(data, "// Managed by FoxTunnel for Firefox · strict v1 ") {
		return 0
	}
	var port int
	if _, err := fmt.Sscanf(data, "// Managed by FoxTunnel for Firefox · strict v1 %d", &port); err == nil && port >= 1024 && port <= 65535 && data == strictPrefs(port) {
		return port
	}
	return 0
}
