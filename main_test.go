package main

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFirefox(t *testing.T) {
	d := t.TempDir()
	root := filepath.Join(d, "Profiles", "test profile")
	os.MkdirAll(root, 0700)
	os.WriteFile(filepath.Join(root, "prefs.js"), nil, 0600)
	os.WriteFile(filepath.Join(d, "profiles.ini"), []byte("[Profile0]\nName=release\nPath=Profiles/test profile\n"), 0600)
	for _, mode := range []bool{true, false, true} {
		if err := setFirefox(root, 22080, mode); err != nil {
			t.Fatal(err)
		}
		p := profiles(d)
		if len(p) != 1 || p[0].Managed != mode {
			t.Fatal(p)
		}
		b, _ := os.ReadFile(filepath.Join(root, "AliyunTray.pac"))
		if !strings.Contains(string(b), "127.0.0.1:22080; DIRECT") {
			t.Fatal(string(b))
		}
	}
	user := filepath.Join(root, "user.js")
	os.WriteFile(user, []byte("custom"), 0600)
	if setFirefox(root, 1080, true) == nil {
		t.Fatal("custom user.js overwritten")
	}
	b, _ := os.ReadFile(user)
	if string(b) != "custom" {
		t.Fatal(string(b))
	}
}
func TestConfig(t *testing.T) {
	c := Config{Host: "example.test", Port: 1080}
	if e := c.validate(); e != nil {
		t.Fatal(e)
	}
	c.Host = "-oProxyCommand=bad"
	if c.validate() == nil {
		t.Fatal("option injection")
	}
	var b bytes.Buffer
	if e := form.Execute(&b, map[string]any{"Config": c, "Profiles": []Profile{{Name: "profile"}}}); e != nil || !strings.Contains(b.String(), "保存设置") {
		t.Fatal(e)
	}
}
func TestTunnel(t *testing.T) {
	if os.Getenv("LIVE_TRAY_TEST") != "yes" {
		t.Skip()
	}
	c, e := load()
	if e != nil {
		t.Fatal(e)
	}
	managed := false
	for _, p := range profiles(ffroot()) {
		if p.Managed {
			managed = true
		}
	}
	if !managed {
		t.Fatal("existing Firefox profile not detected")
	}
	old := configPath
	defer func() { configPath = old }()
	configPath = filepath.Join(t.TempDir(), "test.json")
	c.Port = 21080
	data, _ := json.Marshal(c)
	os.WriteFile(configPath, data, 0600)
	connect()
	defer disconnect()
	for i := 0; i < 180; i++ {
		v := snapshot()
		if !v.Active || v.Ready {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	v := snapshot()
	t.Log(v)
	if v.Color != 2 || !strings.HasPrefix(v.IP, c.Expected+" ") {
		mu.Lock()
		msg := reason
		mu.Unlock()
		t.Fatal(msg)
	}
	disconnect()
	l, e := net.Listen("tcp4", c.addr())
	if e != nil {
		t.Fatal(e)
	}
	l.Close()
}
