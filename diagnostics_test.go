package main

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPortAndManagedRepair(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	busy := l.Addr().(*net.TCPAddr).Port
	port := freePort(busy)
	if port == busy || port < 1024 || port == 47183 {
		t.Fatal(port)
	}
	a := t.TempDir()
	m := t.TempDir()
	if setFirefox(a, busy, true) != nil || setFirefox(m, busy, false) != nil {
		t.Fatal("fixture setup")
	}
	path := filepath.Join(a, "FoxTunnel.pac")
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	ps := []Profile{{Path: a, Managed: true}, {Path: m}}
	edits, managed, err := planBrowser(ps, busy, port)
	if err != nil || !managed || len(edits) != 2 {
		t.Fatal(err, len(edits))
	}
	if err = applyEdits(edits); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	manualData, _ := os.ReadFile(filepath.Join(m, "user.js"))
	if string(data) != pacData(port) || string(manualData) != manual(m, port) {
		t.Fatal("port mismatch")
	}
	if err = os.WriteFile(path, []byte("custom"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = planBrowser(ps, port, busy); err == nil {
		t.Fatal("custom PAC eligible for repair")
	}
	if err = setFirefox(a, port, true); err == nil {
		t.Fatal("custom PAC overwritten")
	}
}
func TestRepairRollback(t *testing.T) {
	d := t.TempDir()
	a := filepath.Join(d, "test.pac")
	b := filepath.Join(d, "existing")
	if err := os.WriteFile(b, []byte("newer"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := applyEdits([]localEdit{{a, nil, []byte("temporary"), true}, {b, []byte("old"), []byte("edit"), false}}); err == nil {
		t.Fatal("stale write")
	}
	if _, err := os.Stat(a); !os.IsNotExist(err) {
		t.Fatal("rollback failed")
	}
	if data, _ := os.ReadFile(b); string(data) != "newer" {
		t.Fatal("changed custom file")
	}
}
func TestPasswordIsolation(t *testing.T) {
	secret := []byte("illustrative secret")
	c := Config{Password: true, Host: "example.test", User: "demo", Port: 1080, CC: "bbr", session: &passwordSession{value: secret}}
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(c)
	if err != nil || strings.Contains(string(data), string(secret)) {
		t.Fatal("password serialized")
	}
	for _, args := range [][]string{c.args(), c.remoteArgs(guardScript, false), c.remoteArgs(verifyScript, true)} {
		line := strings.Join(args, " ")
		if strings.Contains(line, string(secret)) || !strings.Contains(line, "StrictHostKeyChecking=yes") || !strings.Contains(line, "NumberOfPasswordPrompts=1") || !strings.Contains(line, "PreferredAuthentications=password") {
			t.Fatal("unsafe SSH settings")
		}
	}
	c.session.clear()
	if strings.Trim(string(secret), "\x00") != "" {
		t.Fatal("session not cleared")
	}
	c.User = ""
	if c.validate() == nil {
		t.Fatal("empty username")
	}
}
