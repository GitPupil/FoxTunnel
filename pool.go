package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// pool owns a single public loopback listener and independent OpenSSH workers.
// mu protects the current session, worker counters and tray state. No SSH or
// network I/O runs under mu except binding the public loopback listener.
type pool struct {
	cancelProbe context.CancelFunc
	cc          congestion
	cfg         Config
	listener    net.Listener
	ctx         context.Context
	cancel      context.CancelFunc
	done        chan struct{}
	workers     []*worker
	next        int
	available   chan struct{}
	checking    bool
	clients     sync.WaitGroup
}
type worker struct {
	addr             string
	ready            bool
	active, assigned int
	cmd              *exec.Cmd
	stats            *measurements
	retries          int
	retryAt, since   time.Time
	blocked          bool
}

func (p *pool) online() int {
	n := 0
	for _, w := range p.workers {
		if w.ready {
			n++
		}
	}
	return n
}

// Reserve before dialing, so a burst can't select the same idle worker.
// Equal loads rotate, including when all previous connections have closed.
func (p *pool) reserve(tried map[*worker]bool) *worker {
	mu.Lock()
	defer mu.Unlock()
	if p.ctx.Err() != nil {
		return nil
	}
	var best *worker
	index := 0
	now := time.Now()
	for offset := range p.workers {
		i := (p.next + offset) % len(p.workers)
		w := p.workers[i]
		if w.ready && !tried[w] && (best == nil || w.cost(now) < best.cost(now)) {
			best = w
			index = i
		}
	}
	if best != nil {
		best.active++
		p.next = (index + 1) % len(p.workers)
	}
	return best
}
func (w *worker) release() { mu.Lock(); w.active--; mu.Unlock() }

func (p *pool) forward(client net.Conn) {
	defer client.Close()
	tried := make(map[*worker]bool)
	for {
		w := p.reserve(tried)
		if w == nil {
			return
		}
		tried[w] = true
		d := net.Dialer{Timeout: time.Second}
		mu.Lock()
		addr, m := w.addr, w.stats
		if m == nil {
			m = &measurements{}
			w.stats = m
		}
		mu.Unlock()
		backend, err := d.DialContext(p.ctx, "tcp4", addr)
		if err != nil {
			w.release()
			continue
		}
		// Never replay a client's bytes on another tunnel after forwarding starts.
		mu.Lock()
		if !w.ready || w.stats != m {
			mu.Unlock()
			backend.Close()
			w.release()
			continue
		}
		defer w.release()
		defer backend.Close()
		w.assigned++
		mu.Unlock()
		abort := context.AfterFunc(p.ctx, func() { client.Close(); backend.Close() })
		defer abort()
		up, down := m.writers(backend, client)
		copyHalf := func(dst, src net.Conn, writer io.Writer) {
			_, err := io.Copy(writer, src)
			if err != nil {
				dst.Close()
				src.Close()
				return
			}
			dst.(*net.TCPConn).CloseWrite()
		}
		finished := make(chan struct{})
		go func() { defer close(finished); copyHalf(backend, client, up) }()
		copyHalf(client, backend, down)
		<-finished
		return
	}
}
func (p *pool) serve() {
	select {
	case <-p.ctx.Done():
		return
	case <-p.available:
	}
	for {
		client, e := p.listener.Accept()
		if e != nil {
			p.cancel()
			return
		}
		p.clients.Go(func() { p.forward(client) })
	}
}

// Check SOCKS5 negotiation without resolving a hostname or opening a
// connection to an external site.
func socksReady(ctx context.Context, addr string) bool {
	d := net.Dialer{Timeout: 300 * time.Millisecond}
	c, err := d.DialContext(ctx, "tcp4", addr)
	if err != nil {
		return false
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(time.Second))
	if _, err = c.Write([]byte{5, 1, 0}); err != nil {
		return false
	}
	var reply [2]byte
	_, err = io.ReadFull(c, reply[:])
	return err == nil && reply == [2]byte{5, 0}
}

func (p *pool) runWorker(w *worker, slots chan struct{}) error {
	select {
	case slots <- struct{}{}:
	case <-p.ctx.Done():
		return nil
	}
	releaseSlot := sync.OnceFunc(func() { <-slots })
	defer releaseSlot()
	// The OS chooses an unused loopback port. OpenSSH must bind successfully.
	local, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	cfg := p.cfg
	if cfg.Password && cfg.session.rejected.Load() {
		return fmt.Errorf("Permission denied")
	}
	cfg.Port = local.Addr().(*net.TCPAddr).Port
	local.Close()
	args := cfg.args()
	var verified chan bool
	finish := func() error { return nil }
	if cfg.CC != "" {
		if err := p.cc.begin(p.ctx, cfg); err != nil {
			p.cancel()
			return err
		}
		finish = sync.OnceValue(p.cc.end)
		defer func() {
			if finish() != nil {
				p.cancel()
			}
		}()
		args = cfg.remoteArgs(verifyScript, true)
		verified = make(chan bool, 1)
	}
	cmd := exec.CommandContext(p.ctx, tool("ssh"), args...)
	if verified != nil {
		if _, err := cmd.StdinPipe(); err != nil {
			return err
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			return err
		}
		notify := verified
		go func() { s := bufio.NewScanner(out); notify <- s.Scan() && s.Text() == "VERIFIED" }()
	}
	cleanup, err := cfg.prepareSSH(p.ctx, cmd)
	if err != nil {
		return err
	}
	defer cleanup()
	hide(cmd)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	cmd.WaitDelay = 2 * time.Second
	if err = cmd.Start(); err != nil {
		return err
	}
	exited := make(chan struct{})
	go func() { cmd.Wait(); close(exited) }()
	wait := 22 * time.Second
	if cfg.Password {
		wait = 90 * time.Second
	}
	timeout := time.NewTimer(wait)
	defer timeout.Stop()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-exited:
			if cfg.Password && strings.Contains(strings.ToLower(stderr.String()), "permission denied") {
				cfg.session.rejected.Store(true)
			}
			return fmt.Errorf("SSH 启动失败。%s", strings.TrimSpace(stderr.String()))
		case <-p.ctx.Done():
			<-exited
			return nil
		case <-timeout.C:
			cmd.Process.Kill()
			<-exited
			return fmt.Errorf("SSH 启动超时。%s", strings.TrimSpace(stderr.String()))
		case ok := <-verified:
			if !ok {
				cmd.Process.Kill()
				<-exited
				return fmt.Errorf("无法核实隧道算法，请检查远端 ss 和 SSH 权限。%s", strings.TrimSpace(stderr.String()))
			}
			verified = nil
		case <-ticker.C:
			if verified != nil || !socksReady(p.ctx, cfg.addr()) {
				continue
			}
			select {
			case <-exited:
				return fmt.Errorf("SSH 已退出。%s", strings.TrimSpace(stderr.String()))
			default:
			}
			if err := finish(); err != nil {
				p.cancel()
				<-exited
				return err
			}
			mu.Lock()
			first := p.online() == 0
			w.addr = cfg.addr()
			w.stats = &measurements{}
			w.cmd = cmd
			w.ready = true
			w.since = time.Now()
			if p.online() == len(p.workers) {
				reason = ""
			}
			select {
			case <-p.available:
			default:
				close(p.available)
			}
			if first {
				go checkAutomatic(p)
			}
			mu.Unlock()
			// Limit simultaneous handshakes, not the number of established tunnels.
			releaseSlot()
			ticker.Stop()
			timeout.Stop()
			<-exited
			mu.Lock()
			w.ready = false
			mu.Unlock()
			return fmt.Errorf("SSH 已断开。%s", strings.TrimSpace(stderr.String()))
		}
	}
}

func (p *pool) run() {
	if p.cfg.CC != "" {
		go p.cc.heartbeat(p.ctx, p.cancel)
	}
	accepted := make(chan struct{})
	go func() { defer close(accepted); p.serve() }()
	var wg sync.WaitGroup
	limit := 3
	if p.cfg.Password {
		limit = 1
	}
	slots := make(chan struct{}, limit)
	go p.sampleLoop()
	for _, w := range p.workers {
		wg.Go(func() { p.supervise(w, slots) })
	}
	workersDone := make(chan struct{})
	go func() { wg.Wait(); close(workersDone) }()
	select {
	case <-p.ctx.Done():
	case <-workersDone:
	}
	mu.Lock()
	unexpected := p.ctx.Err() == nil
	p.cancel()
	mu.Unlock()
	p.listener.Close()
	<-accepted
	<-workersDone
	p.clients.Wait()
	ccErr := p.cc.close()
	p.cfg.session.clear()
	mu.Lock()
	defer mu.Unlock()
	current = nil
	view = View{CC: p.cfg.CC, Status: "已关闭", Addr: p.cfg.addr(), IP: "—", Total: p.cfg.count()}
	if unexpected {
		fail(reason)
		view.Status = "SSH 已断开 · 查看设置"
	}
	if ccErr != nil {
		fail(ccErr.Error())
		view.Status = "拥塞控制异常 · 查看设置"
		view.RestoreWarning = true
	}
	close(p.done)
}
