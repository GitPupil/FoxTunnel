package main

import (
	"net"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServerBook(t *testing.T) {
	oldPath, oldBase, oldName, oldReason, oldView, oldPool := configPath, base, selectedServer, reason, view, current
	defer func() {
		configPath, base, selectedServer, reason, view, current = oldPath, oldBase, oldName, oldReason, oldView, oldPool
	}()
	base = t.TempDir()
	configPath = filepath.Join(base, "connection.json")
	current = nil
	view = View{}
	legacy := []byte(`{"Host":"home.test","User":"a","Port":1080}`)
	if err := os.WriteFile(configPath, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	read := func() serverBook {
		b, err := loadBook()
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	b := read()
	if b.Name != "home.test" || b.count() != 1 || b.ID == "" {
		t.Fatal("migration")
	}
	if data, _ := os.ReadFile(configPath); string(data) != string(legacy) {
		t.Fatal("unexpected change on read")
	}
	send := func(op, id, name, rev string, shouldPass bool) string {
		t.Helper()
		form := url.Values{"operation": {op}, "serverID": {id}, "serverName": {name}, "revision": {rev}, "host": {"new.test"}, "port": {"28080"}, "user": {"new"}, "auth": {"password"}, "key": {"private-path"}, "tunnels": {"8"}, "cc": {"bbr"}}
		r := httptest.NewRequest("POST", "/servers", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		out, err := updateServer(r)
		if (err == nil) != shouldPass {
			t.Fatalf("%s: unexpected result %v", op, err)
		}
		return out
	}
	send("delete", b.ID, "", b.Revision, false)
	send("store", "", "HOME.test", b.Revision, false)
	send("store", "", "a\nb", b.Revision, false)
	id := send("store", "", "Office", b.Revision, true)
	send("delete", id, "", b.Revision, false)
	b = read()
	if len(b.Others) != 1 || b.Others[0].Key != "" || b.Others[0].Port != 1080 || b.Host != "home.test" {
		t.Fatal("inactive settings")
	}
	current = &pool{}
	send("switch", id, "", b.Revision, false)
	current = nil
	if err := changeCC("cubic"); err != nil {
		t.Fatal(err)
	}
	b = read()
	if len(b.Others) != 1 || b.CC != "cubic" {
		t.Fatal("tray change lost list")
	}
	send("switch", id, "", b.Revision, true)
	b = read()
	if b.Host != "new.test" || b.Port != 1080 || !b.Password || b.CC != "bbr" || b.Tunnels != 8 || b.Others[0].CC != "cubic" || selectedServer != "Office" {
		t.Fatal("incorrect selection")
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	b.Port = l.Addr().(*net.TCPAddr).Port
	if err = b.persist(); err != nil {
		t.Fatal(err)
	}
	if diagnose(b.Port, true, "stale").Outcome != "stale" {
		t.Fatal("stale repair")
	}
	result := diagnose(b.Port, true, b.Revision)
	after := read()
	if result.Outcome != "fixed" || after.Port == b.Port || len(after.Others) != 1 || after.Others[0].Port != after.Port {
		t.Fatal("repair lost inactive settings")
	}
	send("delete", after.Others[0].ID, "", after.Revision, true)
	if len(read().Others) != 0 {
		t.Fatal("not deleted")
	}
}

func TestServersRejectForeignRequests(t *testing.T) {
	for _, method := range []string{"POST", "GET"} {
		r := httptest.NewRequest(method, "/servers", nil)
		r.Header.Set("Origin", "http://untrusted.test")
		w := httptest.NewRecorder()
		serveServers(w, r, "http://localhost")
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
}
