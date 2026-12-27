package main

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSSHPolicy(t *testing.T) {
	c := Config{Host: "example.test", Port: 1080, CC: "bbr"}
	for _, args := range [][]string{c.args(), c.remoteArgs(guardScript, false), c.remoteArgs(verifyScript, true)} {
		for _, opt := range []string{"BatchMode=yes", "StrictHostKeyChecking=yes", "PermitLocalCommand=no", "ControlPath=none"} {
			i := slices.Index(args, opt)
			if i < 1 || args[i-1] != "-o" || i >= slices.Index(args, c.Host) {
				t.Errorf("missing SSH policy %s", opt)
			}
		}
	}
}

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
		b, _ := os.ReadFile(filepath.Join(root, "FoxTunnel.pac"))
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
func TestPrivateKeyLocation(t *testing.T) {
	oldHome := home
	home = t.TempDir()
	t.Cleanup(func() { home = oldHome })
	folder := filepath.Join(home, ".ssh")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	key := filepath.Join(folder, "测试 key")
	if err := os.WriteFile(key, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	c := Config{Host: "example.test", Port: 1080}
	for _, c.Key = range []string{key, filepath.ToSlash(key), "~/.ssh/测试 key"} {
		if err := c.validate(); err != nil {
			t.Fatalf("%q: %v", c.Key, err)
		}
		args := c.args()
		if i := slices.Index(args, "-i"); i < 0 || args[i+1] != key {
			t.Fatalf("unexpected identity argument: %v", args)
		}
	}
	for _, c.Key = range []string{folder, "~/.ssh/missing", "relative", "~/../key", "~/.ssh/../.ssh/测试 key", home + "/../key", key + "\x00"} {
		if c.validate() == nil {
			t.Errorf("accepted %q", c.Key)
		}
	}
	for _, raw := range []string{`\\server\share\key`, `\\?\C:\key`, "//server/share/key", "C:key", "~/%h", "~/${HOME}/key", "~/key\n", "~/../key", home + "/a/../key"} {
		if _, name := keyLocation(raw); name != "" {
			t.Errorf("unsafe path reached filesystem check: %q", raw)
		}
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
	oldPrivacy := privacy
	privacy = privacySettings{Version: noticeVersion, Mode: ipAuto}
	t.Cleanup(func() { privacy = oldPrivacy })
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

func TestLegacyProfile(t *testing.T) {
	d := t.TempDir()
	legacy := filepath.Join(d, "legacy.json")
	current := filepath.Join(d, "connection.json")
	os.WriteFile(legacy, []byte("old"), 0600)
	b, e := readConnection(current, legacy)
	if e != nil || string(b) != "old" {
		t.Fatal(e)
	}
	os.WriteFile(current, []byte("new"), 0600)
	b, e = readConnection(current, legacy)
	if e != nil || string(b) != "new" {
		t.Fatal(e)
	}
	old := strings.ReplaceAll(prefs(d, true), "FoxTunnel", "AliyunTray")
	if e = os.WriteFile(filepath.Join(d, "user.js"), []byte(old), 0600); e != nil {
		t.Fatal(e)
	}
	if e = setFirefox(d, 1080, true); e != nil {
		t.Fatal(e)
	}
	b, e = os.ReadFile(filepath.Join(d, "user.js"))
	if e != nil || string(b) != prefs(d, true) {
		t.Fatal("profile upgrade failed")
	}
}

func TestDocumentationPage(t *testing.T) {
	path := os.Getenv("FOXTUNNEL_DEMO_HTML")
	if path == "" {
		t.Skip("optional screenshot fixture")
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	example := Config{Host: "ssh.example.com", User: "tunnel", Key: "~/.ssh/id_ed25519", Expected: "203.0.113.42", SSHPort: 22, Port: 1080, Tunnels: 4}
	if err = form.Execute(f, map[string]any{"Config": example, "Profiles": []Profile{{Name: "default-release", Managed: true}}}); err != nil {
		t.Fatal(err)
	}
}

func TestBilingualNotice(t *testing.T) {
	var b bytes.Buffer
	if err := form.Execute(&b, map[string]any{"Config": Config{Port: 1080}}); err != nil {
		t.Fatal(err)
	}
	html := b.String()
	for _, fragment := range []string{"仅限合法、获授权的用途", "For lawful, authorized use only", "<details>", "免责声明与使用规范", "Disclaimer and Acceptable Use", "MIT 许可证", "MIT License"} {
		if !strings.Contains(html, fragment) {
			t.Errorf("missing notice text %q", fragment)
		}
	}
	for _, lang := range []string{"zh-CN", "en"} {
		if strings.Count(html, `<h3 lang="`+lang+`">`) != 6 {
			t.Errorf("incomplete notice for %s", lang)
		}
	}
}
