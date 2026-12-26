//go:build ssh_integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHostedSSH(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("TARGET_ENV") != "github-hosted" {
		t.Skip("disposable hosted runners only")
	}
	dir = os.Getenv("FOX_TEST_HOME")
	configPath = filepath.Join(dir, "connection.json")
	c, err := load()
	if err != nil || c.Host != "127.0.0.1" || c.Tunnels != 4 || c.CC != "" || c.validate() != nil {
		t.Fatal("invalid fixture")
	}
	proxy, _ := url.Parse("socks5://" + c.addr())
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxy), DisableKeepAlives: true}, Timeout: 6 * time.Second}
	request := func() error {
		resp, e := client.Get("http://foxtunnel.test:18080/")
		if e != nil {
			return e
		}
		defer resp.Body.Close()
		body, e := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if e != nil || resp.StatusCode != 200 || !bytes.Contains(body, []byte(`id="route">SSH-LOCAL<`)) {
			return fmt.Errorf("unexpected route")
		}
		return nil
	}
	mode := os.Getenv("FOX_TEST_CASE")
	if mode == "password" {
		// Supply the test value instead of showing a dialog. SSH uses the real one-shot askpass channel.
		secret, e := io.ReadAll(io.LimitReader(os.Stdin, 1024))
		if e != nil || len(secret) != 48 {
			t.Fatal("missing disposable credential")
		}
		c.User = "passtest"
		c.Key = ""
		c.Password = true
		c.session = &passwordSession{}
		c.session.once.Do(func() { c.session.value = secret })
		defer c.session.clear()
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, tool("ssh"), c.args()...)
		cleanup, e := c.prepareSSH(ctx, cmd)
		if e != nil {
			t.Fatal(e)
		}
		defer cleanup()
		hide(cmd)
		if e = cmd.Start(); e != nil {
			t.Fatal(e)
		}
		defer func() { cancel(); cmd.Wait() }()
		for range 120 {
			if socksReady(ctx, c.addr()) {
				if e = request(); e != nil {
					t.Fatal(e)
				}
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
		t.Fatal("password session not ready")
	}
	connect()
	defer disconnect()
	mu.Lock()
	p := current
	mu.Unlock()
	if p == nil {
		t.Fatal("pool start failed")
	}
	if mode == "reject" {
		select {
		case <-p.done:
		case <-time.After(35 * time.Second):
			t.Fatal("host mismatch failed")
		}
		if snapshot().Active || !strings.Contains(strings.ToLower(reason), "host key verification failed") {
			t.Fatal("expected host key verification failure")
		}
		return
	}
	if mode != "pool" {
		t.Fatal("unexpected mode")
	}
	wait := func(ok func() bool) {
		t.Helper()
		deadline := time.Now().Add(45 * time.Second)
		for time.Now().Before(deadline) {
			if ok() {
				return
			}
			if !snapshot().Active {
				mu.Lock()
				why := strings.ReplaceAll(reason, c.Key, "[test key]")
				mu.Unlock()
				t.Fatal("pool exited", why)
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatal("timeout waiting for pool")
	}
	wait(func() bool { return snapshot().Online == 4 })
	requests := 0
	batch := func() {
		t.Helper()
		errs := make(chan error, 8)
		for range 8 {
			go func() { errs <- request() }()
		}
		for range 8 {
			if e := <-errs; e != nil {
				t.Fatal(e)
			}
			requests++
		}
		wait(func() bool {
			mu.Lock()
			defer mu.Unlock()
			for _, w := range p.workers {
				if w.active != 0 {
					return false
				}
			}
			return true
		})
	}
	batch()
	seconds, e := strconv.Atoi(os.Getenv("FOX_TEST_SECONDS"))
	if e != nil || seconds < 0 || seconds > 3600 {
		t.Fatal("duration")
	}
	start := time.Now()
	end := start.Add(time.Duration(seconds) * time.Second)
	samples, reconnects := 0, 0
	maxDelay := time.Duration(0)
	measure := func() (int, uint64) {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return runtime.NumGoroutine(), m.HeapAlloc
	}
	g0, h0 := measure()
	next := start
	for time.Now().Before(end) {
		if !time.Now().Before(next) {
			mu.Lock()
			w := p.workers[reconnects%4]
			previous := w.cmd
			mu.Unlock()
			lost := time.Now()
			if err := previous.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			wait(func() bool { return snapshot().Online == 3 })
			batch()
			wait(func() bool { mu.Lock(); defer mu.Unlock(); return w.ready && w.cmd != previous && p.online() == 4 })
			maxDelay = max(maxDelay, time.Since(lost))
			reconnects++
			next = lost.Add(2 * time.Minute)
		}
		batch()
		samples++
		if samples%30 == 0 {
			g, h := measure()
			t.Logf("requests=%d recoveries=%d goroutines=%d heap=%d", requests, reconnects, g, h)
		}
		time.Sleep(2 * time.Second)
	}
	batch()
	g1, h1 := measure()
	if seconds > 0 && (samples < seconds/5 || reconnects < seconds/120 || g1 > g0+32 || h1 > h0+(32<<20)) {
		t.Fatal("insufficient traffic or sustained resource growth")
	}
	disconnect()
	if snapshot().Active {
		t.Fatal("pool still active")
	}
	l, e := net.Listen("tcp4", c.addr())
	if e != nil {
		t.Fatal(e)
	}
	l.Close()
	report := map[string]any{"elapsed_seconds": int(time.Since(start).Seconds()), "requests": requests, "recoveries": reconnects, "max_recovery_ms": maxDelay.Milliseconds(), "goroutines": []int{g0, g1}, "heap_bytes": []uint64{h0, h1}, "port_released": true}
	data, _ := json.Marshal(report)
	if err := os.WriteFile("ssh-metrics.json", data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Log(string(data))
}
