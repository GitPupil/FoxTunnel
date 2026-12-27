package app

import (
	"context"
	"io"
	"net"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPoolSettings(t *testing.T) {
	old := configPath
	defer func() { configPath = old }()
	configPath = filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(configPath, []byte(`{"Host":"test.example","Port":1080}`), 0600)
	c, err := load()
	if err != nil || c.count() != 1 {
		t.Fatal("legacy settings should select one tunnel")
	}
	// A running desktop instance may already be using the default port.
	port := freePort(0)
	if port == 0 {
		t.Fatal("no free loopback port")
	}
	for _, n := range []int{0, -1, 17, 1, 4, 8, 12, 16} {
		values := url.Values{"host": {"test.example"}, "port": {strconv.Itoa(port)}, "tunnels": {strconv.Itoa(n)}}
		r := httptest.NewRequest("POST", "/", strings.NewReader(values.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		_, err := save(r, nil)
		if n < 1 || n > 16 {
			if err == nil {
				t.Fatalf("accepted invalid count %d", n)
			}
			continue
		}
		c, readErr := load()
		if err != nil || readErr != nil || c.count() != n {
			t.Fatalf("%d: %v %v", n, err, readErr)
		}
		var b strings.Builder
		if err := form.Execute(&b, map[string]any{"Config": c}); err != nil || !strings.Contains(b.String(), `value="`+strconv.Itoa(n)+`" selected`) {
			t.Fatal("mode not selected", err)
		}
	}
}
func TestSelection(t *testing.T) {
	a, b, c := &worker{ready: true}, &worker{ready: true}, &worker{}
	p := &pool{ctx: context.Background(), workers: []*worker{a, b, c}}
	for i := range 12 {
		w := p.reserve(nil)
		if w != p.workers[i%2] {
			t.Fatal("ties should rotate")
		}
		w.release()
	}
	a.active = 5
	if p.reserve(nil) != b {
		t.Fatal("load ignored")
	}
	if p.reserve(map[*worker]bool{b: true}) != a {
		t.Fatal("failed backend should be skipped")
	}
	a.ready = false
	b.ready = false
	if p.reserve(nil) != nil {
		t.Fatal("selected unavailable worker")
	}
}
func TestForward(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listen := func() net.Listener {
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
		return l
	}
	front, backend, dead := listen(), listen(), listen()
	dead.Close()
	w := &worker{addr: backend.Addr().String(), ready: true}
	p := &pool{ctx: ctx, cancel: cancel, workers: []*worker{{addr: dead.Addr().String(), ready: true}, w}, available: make(chan struct{}), listener: front}
	close(p.available)
	done := make(chan struct{})
	go func() { defer close(done); p.serve(); p.clients.Wait() }()
	dial := func() net.Conn {
		c, err := net.DialTimeout("tcp4", front.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		c.SetDeadline(time.Now().Add(4 * time.Second))
		return c
	}
	backend.(*net.TCPListener).SetDeadline(time.Now().Add(4 * time.Second))
	c := dial()
	b, e := backend.Accept()
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	b.SetDeadline(time.Now().Add(4 * time.Second))
	isolatedLanguage(t)
	c.Write([]byte("hello"))
	c.(*net.TCPConn).CloseWrite()
	body, err := io.ReadAll(b)
	if err != nil || string(body) != "hello" {
		t.Fatal("upstream", err)
	}
	action(langEnglish)
	if label, _ := snapshot().label(start); label != "Start proxy" {
		t.Fatal(label)
	}
	b.Write([]byte("world"))
	b.Close()
	body, err = io.ReadAll(c)
	if err != nil || string(body) != "world" {
		t.Fatal("downstream", err)
	}
	idle := dial()
	defer idle.Close()
	peer, e := backend.Accept()
	if e != nil {
		t.Fatal(e)
	}
	defer peer.Close()
	// Accept can return before DialContext completes on the forwarding side.
	// Prove the second connection was assigned before cancelling the pool,
	// then leave both ends open and idle to exercise shutdown.
	deadline := time.Now().Add(4 * time.Second)
	if err := peer.SetReadDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	if _, err := idle.Write([]byte{1}); err != nil {
		t.Fatal("second connection write:", err)
	}
	var marker [1]byte
	if _, err := io.ReadFull(peer, marker[:]); err != nil || marker[0] != 1 {
		t.Fatalf("second connection not forwarded: marker=%d err=%v", marker[0], err)
	}
	cancel()
	front.Close()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown blocked by idle client")
	}
	if w.active != 0 || w.assigned != 2 || p.workers[0].active != 0 || p.workers[0].assigned != 0 {
		t.Fatalf("unexpected active/assigned counts: healthy=%d/%d failed=%d/%d",
			w.active, w.assigned, p.workers[0].active, p.workers[0].assigned)
	}
}
func TestOccupiedPort(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	old := configPath
	defer func() { configPath = old }()
	configPath = filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(configPath, []byte(`{"Host":"test.example","Port":`+strconv.Itoa(l.Addr().(*net.TCPAddr).Port)+`,"Tunnels":4}`), 0600)
	connect()
	defer disconnect()
	if snapshot().Active {
		t.Fatal("occupied port accepted")
	}
}
