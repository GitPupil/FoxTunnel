package app

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/base64"
	"errors"
	"io"
	"os/exec"
	"sync"
	"time"
)

//go:embed remote/cc_guard.py
var guardScript string

//go:embed remote/cc_verify.py
var verifyScript string

var ccModes = [...]string{"", "cubic", "bbr"}
var ccLabels = [...]string{"跟随服务器默认配置", "CUBIC", "BBR"}

func ccIndex(s string) int {
	for i, m := range ccModes {
		if m == s {
			return i
		}
	}
	return -1
}

// Only constant scripts and allowlisted algorithm names enter the remote shell.
func (c Config) remoteArgs(script string, forward bool) []string {
	if ccIndex(c.CC) <= 0 {
		panic("invalid congestion mode")
	}
	a := c.args()
	a[0] = "-T"
	if !forward {
		a = c.sshArgs([]string{"-T", "-a", "-x", "-o", "ClearAllForwardings=yes"})
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(script))
	return append(a, "python3 -B -u -c 'import base64;exec(base64.b64decode(\""+encoded+"\"))' "+c.CC)
}

type guard struct {
	cmd   *exec.Cmd
	in    io.WriteCloser
	lines chan string
	done  chan error
}

func (g *guard) exchange(op string, timeout time.Duration) string {
	if op != "" {
		if _, err := io.WriteString(g.in, op+"\n"); err != nil {
			return ""
		}
	}
	select {
	case s := <-g.lines:
		return s
	case <-time.After(timeout):
		return ""
	}
}
func (g *guard) close() error {
	g.in.Close()
	var last string
	timer := time.NewTimer(12 * time.Second)
	defer timer.Stop()
	for {
		select {
		case s, ok := <-g.lines:
			if !ok {
				err := <-g.done
				if last == "INUSE" {
					return errors.New("服务器默认值已恢复，临时模块仍在使用，未强制卸载")
				}
				if err == nil && last == "CLOSED" {
					return nil
				}
				return errors.New("未收到完整恢复确认，请核对服务器拥塞控制设置")
			}
			last = s
		case <-timer.C:
			g.cmd.Process.Kill()
			return errors.New("恢复确认超时，请核对服务器拥塞控制设置")
		}
	}
}
func startGuard(c Config) (*guard, error) {
	cmd := exec.Command(tool("ssh"), c.remoteArgs(guardScript, false)...)
	cleanup, err := c.prepareSSH(context.Background(), cmd)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	hide(cmd)
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		in.Close()
		return nil, e
	}
	if e = cmd.Start(); e != nil {
		return nil, e
	}
	g := &guard{cmd, in, make(chan string, 4), make(chan error, 1)}
	go func() {
		scan := bufio.NewScanner(out)
		for scan.Scan() {
			select {
			case g.lines <- scan.Text():
			default:
			}
		}
		g.done <- cmd.Wait()
		close(g.lines)
	}()
	timeout := 25 * time.Second
	if c.Password {
		timeout = 90 * time.Second
	}
	line := g.exchange("", timeout)
	if line == "READY" {
		return g, nil
	}
	g.close()
	switch line {
	case "BUSY":
		return nil, errors.New("服务器已有 FoxTunnel 拥塞控制会话")
	case "DENIED":
		return nil, errors.New("没有调整服务器拥塞控制的权限")
	default:
		return nil, errors.New("无法启动拥塞控制，请检查 SSH、Linux 权限、Python 3 和内核模块")
	}
}

// Share one change window across concurrent handshakes. The guard keeps the
// original value and module ownership until all workers have been stopped.
type congestion struct {
	sync.Mutex
	g       *guard
	pending int
	failure error
}

func (cc *congestion) begin(ctx context.Context, c Config) error {
	cc.Lock()
	defer cc.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if cc.failure != nil {
		return cc.failure
	}
	if cc.g == nil {
		cc.g, cc.failure = startGuard(c)
		if cc.failure != nil {
			return cc.failure
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if cc.pending == 0 && cc.g.exchange("open", 10*time.Second) != "OK" {
		cc.failure = errors.New("无法安全应用拥塞控制，服务器设置可能已改变")
		return cc.failure
	}
	cc.pending++
	return nil
}
func (cc *congestion) end() error {
	cc.Lock()
	defer cc.Unlock()
	cc.pending--
	if cc.pending == 0 && cc.g.exchange("restore", 10*time.Second) != "OK" {
		cc.failure = errors.New("无法确认服务器默认算法已恢复")
	}
	return cc.failure
}
func (cc *congestion) heartbeat(ctx context.Context, cancel context.CancelFunc) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			cc.Lock()
			if cc.g != nil && cc.g.exchange("ping", 10*time.Second) != "OK" {
				cc.failure = errors.New("拥塞控制会话中断，服务器将在心跳超时后尝试恢复")
				cancel()
			}
			cc.Unlock()
		}
	}
}
func (cc *congestion) close() error {
	cc.Lock()
	defer cc.Unlock()
	if cc.g != nil {
		if e := cc.g.close(); e != nil {
			cc.failure = errors.Join(cc.failure, e)
		}
		cc.g = nil
	}
	return cc.failure
}

// Serialize explicit user actions, including a stop while switching modes.
var actions sync.Mutex

func changeCC(mode string) error {
	actions.Lock()
	defer actions.Unlock()
	mu.Lock()
	book, e := loadBook()
	c := book.Config
	if e != nil || c.Host == "" {
		mu.Unlock()
		return errors.New("请先保存连接设置")
	}
	if c.CC == mode {
		mu.Unlock()
		return nil
	}
	c.CC = mode
	if e = c.validate(); e != nil {
		mu.Unlock()
		return e
	}
	book.Config = c
	if e = book.persist(); e != nil {
		mu.Unlock()
		return e
	}
	active := current != nil
	view.CC = mode
	mu.Unlock()
	if active {
		disconnect()
		mu.Lock()
		failed := view.RestoreWarning
		view.CC = mode
		mu.Unlock()
		if failed {
			return errors.New("恢复未确认，已停止自动切换，请查看设置")
		}
		connect()
	}
	return nil
}

func stopForExit() {
	disconnect()
	mu.Lock()
	warn, msg := view.RestoreWarning, reason
	mu.Unlock()
	if warn {
		alert(msg)
	}
}
