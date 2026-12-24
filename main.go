package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Host, User, Key, Expected string
	SSHPort, Port             int
}

var home, _ = os.UserHomeDir()
var base, _ = os.UserConfigDir()
var dir = filepath.Join(base, "FoxTunnel")
var configPath = filepath.Join(dir, "connection.json")

// Use the previous installation until the first explicit save in FoxTunnel.
func readConnection(path, legacy string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return os.ReadFile(legacy)
	}
	return b, err
}
func load() (Config, error) {
	c := Config{Port: 1080}
	b, e := readConnection(configPath, filepath.Join(base, "AliyunTray", "connection.json"))
	if e == nil {
		e = json.Unmarshal(b, &c)
	}
	return c, e
}
func (c Config) key() string {
	if strings.HasPrefix(c.Key, "~/") {
		return filepath.Join(home, c.Key[2:])
	}
	return c.Key
}
func (c Config) validate() error {
	if !regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:-]*$`).MatchString(c.Host) || !regexp.MustCompile(`^([a-zA-Z0-9_][a-zA-Z0-9_.-]*)?$`).MatchString(c.User) {
		return errors.New("请检查服务器地址和用户名")
	}
	if c.SSHPort < 0 || c.SSHPort > 65535 || c.Port < 1024 || c.Port > 65535 || c.Port == 47183 {
		return errors.New("端口超出范围或本机端口 47183 已保留")
	}
	if c.Expected != "" && net.ParseIP(c.Expected) == nil {
		return errors.New("请检查预期出口 IP")
	}
	if c.Key != "" {
		f, e := os.Stat(c.key())
		if e != nil || !filepath.IsAbs(c.key()) || !f.Mode().IsRegular() {
			return errors.New("找不到私钥，请填写本机完整路径或使用 ~/.ssh/…")
		}
	}
	return nil
}
func write(path string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".tray-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func (c Config) addr() string { return "127.0.0.1:" + strconv.Itoa(c.Port) }
func (c Config) args() []string {
	a := []string{"-NT", "-a", "-x", "-D", c.addr(), "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "-o", "ExitOnForwardFailure=yes", "-o", "ConnectTimeout=15", "-o", "ServerAliveInterval=30", "-o", "ServerAliveCountMax=3", "-o", "ControlMaster=no", "-o", "ControlPath=none", "-o", "ForkAfterAuthentication=no"}
	if c.User != "" {
		a = append(a, "-l", c.User)
	}
	if c.SSHPort != 0 {
		a = append(a, "-p", strconv.Itoa(c.SSHPort))
	}
	if c.Key != "" {
		a = append(a, "-o", "IdentitiesOnly=yes", "-i", c.key())
	}
	return append(a, c.Host)
}
func probe(ctx context.Context, c Config) (string, string) {
	status := "隧道运行中 · 出口检测失败"
	for _, url := range []string{"https://api.ipify.org", "https://checkip.amazonaws.com/"} {
		cmd := exec.CommandContext(ctx, tool("curl"), "-q", "-4fsS", "--max-time", "35", "--noproxy", "", "--proxy", "socks5h://"+c.addr(), url)
		hide(cmd)
		out, e := cmd.Output()
		if x, ok := e.(*exec.ExitError); ok && x.ExitCode() == 28 {
			status = "隧道运行中 · 出口检测超时"
		}
		ip := strings.TrimSpace(string(out))
		if e == nil && net.ParseIP(ip) != nil {
			return ip, ""
		}
	}
	return "", status
}

const (
	info = iota
	ipLine
	endpoint
	start
	stop
	refresh
	browser
	settings
	quit
)

var titles = []string{"FoxTunnel", "出口 IP   —", "SOCKS5", "开启代理", "关闭代理", "刷新出口 IP", "用 Firefox 查看实际出口", "连接与 Firefox 设置…", "退出并关闭代理"}

type View struct {
	Status, IP, Addr string
	Color            int
	Active, Ready    bool
}

var mu sync.Mutex
var view = View{Status: "已关闭", IP: "—"}
var child *exec.Cmd
var cancel context.CancelFunc
var ctx context.Context
var done chan struct{}
var reason string

func snapshot() View { mu.Lock(); defer mu.Unlock(); return view }
func (v View) label(i int) (string, bool) {
	switch i {
	case info:
		return "FoxTunnel  ·  " + v.Status, false
	case ipLine:
		return "出口 IP   " + v.IP, false
	case endpoint:
		return "SOCKS5   " + v.Addr, false
	case start:
		return titles[i], !v.Active
	case stop:
		return titles[i], v.Active
	case refresh:
		return titles[i], v.Ready
	}
	return titles[i], true
}
func fail(msg string) { reason = msg; view.Status = "连接失败 · 查看设置"; view.Color = 1 }
func connect() {
	mu.Lock()
	defer mu.Unlock()
	if child != nil {
		return
	}
	c, e := load()
	if e != nil {
		fail("请先保存连接设置")
		return
	}
	if e = c.validate(); e != nil {
		fail(e.Error())
		return
	}
	l, e := net.Listen("tcp4", c.addr())
	if e != nil {
		fail("本机端口已占用")
		return
	}
	l.Close()
	cmd := exec.Command(tool("ssh"), c.args()...)
	hide(cmd)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if e = cmd.Start(); e != nil {
		fail(e.Error())
		return
	}
	child = cmd
	reason = ""
	ctx, cancel = context.WithCancel(context.Background())
	done = make(chan struct{})
	view = View{Status: "连接中", Addr: c.addr(), IP: "—", Active: true, Color: 1}
	go func() {
		cmd.Wait()
		mu.Lock()
		defer mu.Unlock()
		manual := ctx.Err() != nil
		cancel()
		child = nil
		close(done)
		view = View{Status: "已关闭", Addr: c.addr(), IP: "—"}
		if !manual {
			fail("SSH 已断开。" + strings.TrimSpace(stderr.String()))
			view.Status = "SSH 已断开 · 查看设置"
		}
	}()
	go func() {
		for i := 0; i < 100; i++ {
			time.Sleep(250 * time.Millisecond)
			mu.Lock()
			if child != cmd {
				mu.Unlock()
				return
			}
			mu.Unlock()
			conn, err := net.DialTimeout("tcp4", c.addr(), 200*time.Millisecond)
			if err == nil {
				conn.Close()
				check(cmd, c)
				return
			}
		}
		mu.Lock()
		if child == cmd {
			cmd.Process.Kill()
		}
		mu.Unlock()
	}()
}
func check(cmd *exec.Cmd, c Config) {
	mu.Lock()
	if cmd == nil || child != cmd || view.Status == "检测中" {
		mu.Unlock()
		return
	}
	view.Status = "检测中"
	view.IP = "—"
	view.Color = 1
	view.Ready = false
	current := ctx
	mu.Unlock()
	result, problem := probe(current, c)
	mu.Lock()
	defer mu.Unlock()
	if child != cmd || current.Err() != nil {
		return
	}
	view.Ready = true
	if result == "" {
		view.Status = problem
		return
	}
	view.IP = result + "   " + time.Now().Format("15:04:05")
	if c.Expected != "" && result != c.Expected {
		view.Status = "出口不符"
		return
	}
	view.Status = "已连接"
	view.Color = 2
}
func disconnect() {
	mu.Lock()
	if child == nil {
		mu.Unlock()
		return
	}
	cancel()
	child.Process.Kill()
	wait := done
	mu.Unlock()
	<-wait
}
func action(i int) {
	switch i {
	case start:
		if c, e := load(); e != nil || c.Host == "" {
			openSettings()
		} else {
			connect()
		}
	case stop:
		disconnect()
	case refresh:
		mu.Lock()
		cmd := child
		mu.Unlock()
		c, _ := load()
		check(cmd, c)
	case browser:
		if err := openURL("https://checkip.amazonaws.com/", true); err != nil {
			alert("无法打开 Firefox，请检查是否已安装。")
		}
	case settings:
		openSettings()
	case quit:
		disconnect()
		os.Exit(0)
	}
}
func main() {
	if err := os.MkdirAll(dir, 0700); err != nil {
		alert(err.Error())
		return
	}
	lock, err := net.Listen("tcp4", "127.0.0.1:47183")
	if err != nil {
		alert("程序已运行或本机端口 47183 被占用。")
		return
	}
	defer lock.Close()
	go func() {
		for {
			c, e := lock.Accept()
			if e != nil {
				return
			}
			c.Close()
		}
	}()
	c, e := load()
	view.Addr = c.addr()
	if e != nil || c.Host == "" {
		view.Status = "请配置连接"
		go openSettings()
	} else if len(os.Args) == 2 && os.Args[1] == "--connect" {
		connect()
	}
	runTray()
	disconnect()
}
