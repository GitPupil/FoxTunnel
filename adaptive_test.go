package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAdaptiveChoice(t *testing.T) {
	now := time.Now()
	slow := &worker{ready: true, stats: &measurements{throughput: 16000, lastRate: now, latency: 1000, lastDelay: now}}
	fast := &worker{ready: true, stats: &measurements{throughput: 130000, lastRate: now, latency: 280, lastDelay: now}}
	p := &pool{ctx: context.Background(), workers: []*worker{slow, fast}}
	if p.reserve(nil) != fast {
		t.Fatal("failed to prefer speed and latency")
	}
	fast.active = 20
	if p.reserve(nil) != slow {
		t.Fatal("overloaded route still preferred")
	}
	fast.active = 0
	slow.active = 0
	if slow.cost(now.Add(2*time.Minute)) != fast.cost(now.Add(2*time.Minute)) {
		t.Fatal("stale measurements retained")
	}
	fast.stats.throughput = slow.stats.throughput
	if fast.cost(now) >= slow.cost(now) {
		t.Fatal("latency ignored")
	}
	fast.stats.latency = slow.stats.latency
	fast.stats.throughput = 200000
	if fast.cost(now) >= slow.cost(now) {
		t.Fatal("speed ignored")
	}
}
func TestTransferSamples(t *testing.T) {
	m := &measurements{}
	up, down := m.writers(io.Discard, io.Discard)
	up.Write([]byte{5, 1, 0})
	down.Write([]byte{5})
	down.Write([]byte{0})
	up.Write([]byte{5, 1, 0, 1, 127, 0, 0, 1, 1, 55})
	time.Sleep(2 * time.Millisecond) // model a nonzero remote CONNECT round trip
	down.Write([]byte{5, 0})
	down.Write(make([]byte, 8192))
	m.sample(time.Now(), 1)
	if m.latency <= 0 || m.rx != 8196 || m.tx != 13 || m.throughput != 8196 {
		t.Fatalf("unexpected sample %+v", m)
	}
	m.sample(time.Now(), 1)
	if m.rx != 0 || m.tx != 0 || m.throughput != 8196 {
		t.Fatal("incorrect idle sample")
	}
	var page bytes.Buffer
	if err := dashboard.Execute(&page, "testnonce"); err != nil || !strings.Contains(page.String(), `nonce="testnonce"`) {
		t.Fatal("monitor template", err)
	}
}
func TestBackoff(t *testing.T) {
	if retryDelay(0) != 2*time.Second || retryDelay(1) != 4*time.Second || retryDelay(25) != time.Minute {
		t.Fatal("retry limit")
	}
	if retryable(errors.New("Permission denied (publickey)")) || retryable(errors.New("Host key verification failed")) || !retryable(errors.New("Connection reset")) {
		t.Fatal("failure classification")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if waitRetry(ctx, time.Minute) {
		t.Fatal("retry after disconnect")
	}
}
func TestLiveReconnect(t *testing.T) {
	if os.Getenv("FOXTUNNEL_RECONNECT_TEST") != "yes" {
		t.Skip("opt-in live SSH test")
	}
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	old := configPath
	defer func() { configPath = old }()
	configPath = filepath.Join(t.TempDir(), "temporary.json")
	c.Tunnels = 2
	c.Port = 21080
	b, _ := json.Marshal(c)
	if e := write(configPath, b); e != nil {
		t.Fatal(e)
	}
	connect()
	defer disconnect()
	wait := func(pred func() bool) {
		t.Helper()
		for i := 0; i < 450; i++ {
			if pred() {
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
		t.Fatal("timeout", snapshot(), readings())
	}
	wait(func() bool { return snapshot().Color == 2 })
	mu.Lock()
	p := current
	cmd := p.workers[0].cmd
	mu.Unlock()
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	wait(func() bool { return snapshot().Online == 1 })
	wait(func() bool { r := readings(); return r.Online == 2 && r.Rows[0].Retries > 0 })
	mu.Lock()
	replaced := cmd != p.workers[0].cmd
	mu.Unlock()
	if !replaced {
		t.Fatal("no replacement SSH process")
	}
	check(p)
	if snapshot().Color != 2 {
		t.Fatal(snapshot())
	}
	t.Log("reconnected", readings())
	mu.Lock()
	cmd = p.workers[1].cmd
	mu.Unlock()
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	wait(func() bool { return snapshot().Online == 1 })
	disconnect()
	time.Sleep(2500 * time.Millisecond)
	if snapshot().Active || p.workers[1].retries != 0 {
		t.Fatal("restarted after stop")
	}
}

func TestMonitorReadings(t *testing.T) {
	mu.Lock()
	prev := current
	current = &pool{workers: []*worker{
		{ready: true, active: 3, stats: &measurements{rx: 4096, tx: 1024, latency: 300, lastDelay: time.Now()}},
		{ready: true, active: 1, stats: &measurements{rx: 2048, tx: 1024}},
		{retries: 2, retryAt: time.Now().Add(3 * time.Second)},
	}}
	mu.Unlock()
	defer func() { mu.Lock(); current = prev; mu.Unlock() }()
	data := readings()
	if data.Online != 2 || data.Total != 3 || data.Active != 4 || data.Down != "6.0 KiB/s" || data.Up != "2.0 KiB/s" || data.Rows[1].Load != 50 || data.Rows[0].Delay != "300 ms" || !strings.Contains(data.Rows[2].State, "重试") {
		t.Fatalf("bad readings: %+v", data)
	}
}
