package main

import (
	"context"
	"io"
	"math"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// Each generation gets fresh counters. A finishing stream from an earlier
// generation cannot train the replacement connection.
type measurements struct {
	down, up                    atomic.Uint64
	lastDown, lastUp            uint64
	rx, tx, throughput, latency float64
	lastRate, lastDelay         time.Time
}
type countedWriter struct {
	dst   io.Writer
	count *atomic.Uint64
	first func([]byte)
}

func (c *countedWriter) Write(b []byte) (int, error) {
	if c.first != nil && len(b) > 0 {
		c.first(b)
	}
	n, err := c.dst.Write(b)
	c.count.Add(uint64(n))
	return n, err
}

// Time a SOCKS5 CONNECT response, not the near-zero localhost TCP handshake.
// Count only protocol offsets; retain neither destinations nor payloads.
func (m *measurements) writers(toServer, toClient io.Writer) (*countedWriter, *countedWriter) {
	up := &countedWriter{dst: toServer, count: &m.up}
	down := &countedWriter{dst: toClient, count: &m.down}
	var greeted atomic.Bool
	var started atomic.Pointer[time.Time]
	up.first = func(b []byte) {
		if !greeted.Load() {
			return
		}
		now := time.Now()
		started.Store(&now)
		up.first = nil
	}
	offset := 0
	down.first = func(b []byte) {
		for _, v := range b {
			switch offset {
			case 0, 2:
				if v != 5 {
					down.first = nil
					return
				}
			case 1:
				if v != 0 {
					down.first = nil
					return
				}
				greeted.Store(true)
			case 3:
				down.first = nil
				if ts := started.Load(); ts != nil && v == 0 {
					elapsed := float64(time.Since(*ts)) / float64(time.Millisecond)
					mu.Lock()
					if time.Since(m.lastDelay) > 90*time.Second {
						m.latency = 0
					}
					m.latency = smooth(m.latency, elapsed)
					m.lastDelay = time.Now()
					mu.Unlock()
				}
				return
			}
			offset++
		}
	}
	return up, down
}
func smooth(old, x float64) float64 {
	if old == 0 {
		return x
	}
	return old*0.65 + x*0.35
}
func (m *measurements) sample(now time.Time, seconds float64) {
	down, up := m.down.Load(), m.up.Load()
	m.rx = float64(down-m.lastDown) / seconds
	m.tx = float64(up-m.lastUp) / seconds
	m.lastDown, m.lastUp = down, up
	// Avoid treating mostly idle keep-alives as evidence of low capacity.
	if m.rx >= 4096 {
		if now.Sub(m.lastRate) > time.Minute {
			m.throughput = 0
		}
		m.throughput = smooth(m.throughput, m.rx)
		m.lastRate = now
	}
}
func (p *pool) sampleLoop() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	prev := time.Now()
	for {
		select {
		case <-p.ctx.Done():
			return
		case now := <-t.C:
			mu.Lock()
			for _, w := range p.workers {
				if w.stats != nil {
					w.stats.sample(now, now.Sub(prev).Seconds())
				}
			}
			mu.Unlock()
			prev = now
		}
	}
}

// Lower scores win. Unknown or stale samples get neutral priors. Bound the
// weight of a burst and penalize busy links to avoid concentrating all work.
func (w *worker) cost(now time.Time) float64 {
	cost := 1 + float64(w.active)
	m := w.stats
	if m == nil {
		return cost
	}
	if m.throughput > 0 && now.Sub(m.lastRate) < 60*time.Second {
		speed := min(4.0, max(.25, m.throughput/(64*1024)))
		cost /= math.Sqrt(speed)
		if w.active > 0 {
			cost *= 1 + .65*min(1.0, m.rx/m.throughput)
		}
	}
	if m.latency > 0 && now.Sub(m.lastDelay) < 90*time.Second {
		cost *= math.Sqrt(min(6.0, max(.5, m.latency/500)))
	}
	return cost
}

func retryDelay(n int) time.Duration { return min(time.Minute, 2*time.Second<<min(n, 5)) }
func retryable(err error) bool {
	if err == nil || os.IsNotExist(err) || os.IsPermission(err) {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, s := range []string{"permission denied", "host key verification failed", "remote host identification has changed", "bad configuration option", "bad owner or permissions", "invalid format", "no matching host key", "too many authentication failures"} {
		if strings.Contains(msg, s) {
			return false
		}
	}
	return true
}
func (p *pool) supervise(w *worker, slots chan struct{}) {
	failures := 0
	for p.ctx.Err() == nil {
		err := p.runWorker(w, slots)
		mu.Lock()
		if p.ctx.Err() != nil || err == nil {
			mu.Unlock()
			return
		}
		reason = err.Error()
		w.ready = false
		if !retryable(err) {
			w.blocked = true
			mu.Unlock()
			return
		}
		if !w.since.IsZero() && time.Since(w.since) >= time.Minute {
			failures = 0
		}
		w.since = time.Time{}
		wait := retryDelay(failures)
		failures++
		w.retryAt = time.Now().Add(wait)
		mu.Unlock()
		if !waitRetry(p.ctx, wait) {
			return
		}
		mu.Lock()
		w.retries++
		w.retryAt = time.Time{}
		mu.Unlock()
	}
}
func waitRetry(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return ctx.Err() == nil
	}
}
