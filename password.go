package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Each OpenSSH process gets a single-use reply channel. Its environment
// contains a capability, never the password. No password reaches the web UI.
const askEnv = "FOXTUNNEL_ASKPASS_ONCE"

func init() {
	if raw := os.Getenv(askEnv); raw != "" {
		if answerPassword(raw, os.Stdout) == nil {
			os.Exit(0)
		}
		os.Exit(1)
	}
}

func answerPassword(raw string, out io.Writer) error {
	port, token, found := strings.Cut(raw, "/")
	if !found || len(token) != len(rand.Text()) || strings.Trim(port, "0123456789") != "" {
		return errors.New("invalid channel")
	}
	conn, err := net.DialTimeout("tcp4", "127.0.0.1:"+port, time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(75 * time.Second))
	if _, err = io.WriteString(conn, token); err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(conn, 4096))
	if n == 0 {
		return io.EOF
	}
	return err
}

type passwordSession struct {
	once     sync.Once
	rejected atomic.Bool
	value    []byte
}

func (s *passwordSession) clear() {
	if s != nil {
		clear(s.value)
		s.value = nil
	}
}

func (c Config) prepareSSH(ctx context.Context, cmd *exec.Cmd) (func(), error) {
	if !c.Password {
		return func() {}, nil
	}
	if c.session == nil {
		return nil, errors.New("missing password session")
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, err
	}
	_, port, _ := net.SplitHostPort(l.Addr().String())
	token := rand.Text()
	cmd.Env = append(cmd.Environ(), "SSH_ASKPASS="+exe, "SSH_ASKPASS_REQUIRE=force", "DISPLAY=foxtunnel", askEnv+"="+port+"/"+token)
	done := make(chan struct{})
	ctx, cancel := context.WithTimeout(ctx, 70*time.Second)
	go func() {
		defer close(done)
		defer l.Close()
		l.SetDeadline(time.Now().Add(45 * time.Second))
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			conn.SetReadDeadline(time.Now().Add(time.Second))
			buf := make([]byte, len(token))
			if _, err = io.ReadFull(conn, buf); err != nil || string(buf) != token {
				conn.Close()
				continue
			}
			defer conn.Close()
			c.session.once.Do(func() {
				secret, e := promptPassword(ctx, c)
				if e != nil || len(secret) == 0 || len(secret) > 1023 || bytes.IndexAny(secret, "\x00\r\n") >= 0 {
					c.session.rejected.Store(true)
					clear(secret)
					return
				}
				c.session.value = secret
			})
			if ctx.Err() == nil && len(c.session.value) > 0 {
				conn.SetWriteDeadline(time.Now().Add(time.Second))
				conn.Write(c.session.value)
				conn.Write([]byte{'\n'})
			}
			return
		}
	}()
	return func() { cancel(); l.Close(); <-done }, nil
}

func (c Config) passwordLabel() string {
	port := c.SSHPort
	if port == 0 {
		port = 22
	}
	label := "输入 SSH 密码，仅本次使用"
	if currentLanguage().Code == "en" {
		label = "Enter SSH password for this session"
	}
	return label + "\n" + c.User + "@" + net.JoinHostPort(c.Host, strconv.Itoa(port))
}
