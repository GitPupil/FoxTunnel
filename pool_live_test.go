package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// Explicit opt-in only. One public test port, no writes to user settings.
// Exercise eight HTTPS requests through the same SOCKS endpoint in each mode.
func TestLivePool(t *testing.T) {
	if os.Getenv("FOXTUNNEL_LIVE_POOL") != "yes" {
		t.Skip("requires a configured SSH server")
	}
	oldPrivacy := privacy
	privacy = privacySettings{Version: noticeVersion, Mode: ipAuto}
	t.Cleanup(func() { privacy = oldPrivacy })
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	old := configPath
	defer func() { configPath = old }()
	configPath = filepath.Join(t.TempDir(), "pool.json")
	c.Port = 21080
	for _, count := range []int{1, 4, 8} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			c.Tunnels = count
			b, _ := json.Marshal(c)
			if err := write(configPath, b); err != nil {
				t.Fatal(err)
			}
			connect()
			defer disconnect()
			until := time.Now().Add(95 * time.Second)
			for time.Now().Before(until) {
				v := snapshot()
				if !v.Active || v.Online == count && v.Ready {
					break
				}
				time.Sleep(200 * time.Millisecond)
			}
			v := snapshot()
			if v.Color != 2 || v.Online != count {
				mu.Lock()
				msg := reason
				mu.Unlock()
				t.Fatal(v, msg)
			}
			mu.Lock()
			p := current
			for _, w := range p.workers {
				w.assigned = 0
			}
			mu.Unlock()
			t.Log("ready", v)
			var wg sync.WaitGroup
			var sizes [8]int64
			start := time.Now()
			for i := range sizes {
				wg.Go(func() {
					cmd := exec.Command(tool("curl"), "-q", "-4fsS", "--max-time", "25", "--proxy", "socks5h://"+c.addr(), "--noproxy", "", "-o", os.DevNull, "-w", "%{http_code} %{size_download}", "https://speed.cloudflare.com/__down?bytes=4194304")
					hide(cmd)
					out, e := cmd.Output()
					var code int
					var n int64
					fmt.Sscan(string(out), &code, &n)
					if code == 200 && (e == nil || cmd.ProcessState.ExitCode() == 28) {
						sizes[i] = n
					}
				})
			}
			wg.Wait()
			var sum int64
			for _, n := range sizes {
				sum += n
			}
			mu.Lock()
			var used []int
			for _, w := range p.workers {
				used = append(used, w.assigned)
			}
			mu.Unlock()
			t.Logf("distribution %v, bytes %v, %.2f KiB/s including startup", used, sizes, float64(sum)/1024/time.Since(start).Seconds())
			if sum == 0 {
				t.Error("no successful downloads")
			}
			for _, n := range used {
				if n == 0 {
					t.Error("unused tunnel")
				}
			}
			if count == 8 {
				// Terminate only one worker of this disposable session.
				mu.Lock()
				cmd := p.workers[0].cmd
				mu.Unlock()
				if err := cmd.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				for i := 0; i < 50 && snapshot().Online != 7; i++ {
					time.Sleep(100 * time.Millisecond)
				}
				if snapshot().Online != 7 {
					t.Fatal("missing degraded state")
				}
				check(p)
				t.Log("after losing one worker", snapshot())
				if snapshot().Status != "已连接" {
					t.Fatal("remaining workers did not carry traffic")
				}
			}
			disconnect()
			l, err := net.Listen("tcp4", c.addr())
			if err != nil {
				t.Fatal(err)
			}
			l.Close()
			for _, w := range p.workers {
				if w.cmd.ProcessState == nil || w.active != 0 {
					t.Fatal("worker not cleaned up")
				}
			}
		})
	}
}
