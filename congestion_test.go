package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCCModes(t *testing.T) {
	old := configPath
	defer func() { configPath = old; mu.Lock(); view = View{Status: "已关闭", IP: "—"}; mu.Unlock() }()
	configPath = filepath.Join(t.TempDir(), "config.json")
	if err := write(configPath, []byte(`{"Host":"example.test","Port":1080,"Tunnels":8}`)); err != nil {
		t.Fatal(err)
	}
	c, _ := load()
	if c.CC != "" || strings.Contains(strings.Join(c.args(), " "), "python") {
		t.Fatal("legacy changed")
	}
	for i, mode := range []string{"bbr", "cubic", ""} {
		if err := changeCC(mode); err != nil {
			t.Fatal(err)
		}
		c, e := load()
		if e != nil || c.CC != mode || c.Tunnels != 8 || snapshot().Active {
			t.Fatal(i)
		}
		var b bytes.Buffer
		if err := form.Execute(&b, map[string]any{"Config": c}); err != nil || !strings.Contains(b.String(), `value="`+mode+`" selected`) {
			t.Fatal("form", err)
		}
		if label, on := snapshot().label(ccDefault + ccIndex(mode)); on || !strings.HasPrefix(label, "✓") {
			t.Fatal(label)
		}
		if mode != "" {
			for _, forward := range []bool{false, true} {
				a := c.remoteArgs(guardScript, forward)
				if a[0] != "-T" || strings.Contains(strings.Join(a, " "), " -D ") != forward || a[len(a)-2] != c.Host {
					t.Fatal("flags")
				}
			}
		}
	}
	if changeCC("bbr; bad") == nil {
		t.Fatal("invalid mode accepted")
	}
}

// Opt in only on a dedicated Linux test host with permission to change TCP defaults.
func TestLiveCC(t *testing.T) {
	if os.Getenv("FOXTUNNEL_LIVE_CC") != "yes" {
		t.Skip()
	}
	c, e := load()
	if e != nil {
		t.Fatal(e)
	}
	old := configPath
	defer func() { configPath = old }()
	configPath = filepath.Join(t.TempDir(), "test.json")
	c.Port = 21535
	c.Tunnels = 8
	c.CC = ""
	b, _ := json.Marshal(c)
	if e = write(configPath, b); e != nil {
		t.Fatal(e)
	}
	state := func() string {
		a := c.sshArgs([]string{"-T", "-a", "-x", "-o", "ClearAllForwardings=yes"})
		out, e := exec.Command(tool("ssh"), append(a, "sysctl -n net.ipv4.tcp_congestion_control net.ipv4.tcp_available_congestion_control net.core.default_qdisc")...).Output()
		if e != nil {
			t.Fatal(e)
		}
		return strings.TrimSpace(string(out))
	}
	orig := state()
	t.Log("initial", orig)
	defer func() {
		disconnect()
		after := state()
		t.Log("final", after)
		if after != orig || snapshot().RestoreWarning {
			t.Error("restore failed")
		}
	}()
	if strings.HasPrefix(orig, "cubic\n") {
		trial := c
		trial.CC = "bbr"
		g, err := startGuard(trial)
		if err != nil {
			t.Fatal(err)
		}
		if g.exchange("open", 10*time.Second) != "OK" {
			g.close()
			t.Fatal("open failed")
		}
		if err = g.cmd.Process.Kill(); err != nil {
			g.close()
			t.Fatal(err)
		}
		g.close()
		for i := 0; i < 12; i++ {
			time.Sleep(time.Second)
			if state() == orig {
				t.Log("abrupt guard loss restored")
				break
			}
			if i == 11 {
				t.Fatal("rollback timeout")
			}
		}
	}
	wait := func(mode string) {
		for i := 0; i < 240; i++ {
			v := snapshot()
			if v.CC == mode && v.Online == 8 && v.Color == 2 {
				s := state()
				t.Log(mode, "8/8, exit checked, server:", s)
				if strings.Split(s, "\n")[0] != strings.Split(orig, "\n")[0] {
					t.Fatal("default not restored")
				}
				return
			}
			if !v.Active {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		mu.Lock()
		msg := reason
		mu.Unlock()
		t.Fatal("failed", mode, snapshot().Online, msg)
	}
	connect()
	wait("")
	for _, m := range []string{"bbr", "cubic", ""} {
		if e = changeCC(m); e != nil {
			t.Fatal(e)
		}
		wait(m)
		if m == "bbr" {
			mu.Lock()
			p := current.workers[0].cmd.Process
			mu.Unlock()
			if e = p.Kill(); e != nil {
				t.Fatal(e)
			}
			time.Sleep(time.Second)
			if snapshot().Online != 7 {
				t.Fatal("did not lose worker")
			}
			wait("bbr")
		}
	}
}
