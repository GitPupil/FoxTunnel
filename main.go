package main

import (
	"context"
	"errors"
	"fmt"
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
	Password                  bool `json:"Password,omitempty"`
	session                   *passwordSession
	CC                        string `json:"CC,omitempty"`
	SSHPort, Port, Tunnels    int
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
	book, err := loadBook()
	return book.Config, err
}
func (c Config) key() string {
	if strings.HasPrefix(c.Key, "~/") {
		return filepath.Join(home, c.Key[2:])
	}
	return c.Key
}
func (c Config) count() int {
	if c.Tunnels == 0 {
		return 1
	}
	return c.Tunnels
}
func (c Config) mode() string {
	switch c.count() {
	case 1:
		return "标准"
	case 4:
		return "均衡"
	case 8:
		return "高速"
	}
	return "自定义"
}
func (c Config) validate() error {
	if ccIndex(c.CC) < 0 {
		return errors.New("未知拥塞控制模式")
	}
	if c.count() < 1 || c.count() > 16 {
		return errors.New("隧道数量必须为 1 至 16")
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:-]*$`).MatchString(c.Host) || !regexp.MustCompile(`^([a-zA-Z0-9_][a-zA-Z0-9_.-]*)?$`).MatchString(c.User) {
		return errors.New("请检查服务器地址和用户名")
	}
	if c.SSHPort < 0 || c.SSHPort > 65535 || c.Port < 1024 || c.Port > 65535 || c.Port == 47183 {
		return errors.New("端口超出范围或本机端口 47183 已保留")
	}
	if c.Expected != "" && net.ParseIP(c.Expected) == nil {
		return errors.New("请检查预期出口 IP")
	}
	if c.Password && (c.User == "" || c.Key != "") {
		return errors.New("密码登录需要用户名，请勿同时指定私钥")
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
	return c.sshArgs([]string{"-NT", "-a", "-x", "-D", c.addr()})
}
func (c Config) sshArgs(prefix []string) []string {
	batch := "BatchMode=yes"
	if c.Password {
		batch = "BatchMode=no"
		prefix = append(prefix, "-F", "none", "-o", "PreferredAuthentications=password", "-o", "PasswordAuthentication=yes", "-o", "NumberOfPasswordPrompts=1", "-o", "PubkeyAuthentication=no", "-o", "KbdInteractiveAuthentication=no")
	}
	a := append(prefix, "-o", batch, "-o", "StrictHostKeyChecking=yes", "-o", "ExitOnForwardFailure=yes", "-o", "ConnectTimeout=15", "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=3", "-o", "ControlMaster=no", "-o", "ControlPath=none", "-o", "ForkAfterAuthentication=no")
	// Do not run per-login desktop commands for each tunnel or reconnect.
	a = append(a, "-o", "PermitLocalCommand=no")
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
	poolStatus
	monitor
	ccDefault
	ccCubic
	ccBBR
	start
	stop
	refresh
	browser
	settings
	langAuto
	langChinese
	langEnglish
	quit
)

var titles = []string{"FoxTunnel", "出口 IP   —", "SOCKS5", "隧道", "实时网速与负载", "跟随服务器默认配置", "CUBIC", "BBR", "开启代理", "关闭代理", "刷新出口 IP", "用 Firefox 查看实际出口", "连接与 Firefox 设置…", "跟随系统", "简体中文", "English", "退出并关闭代理"}

type View struct {
	Language                     Language
	Server, Status, IP, Addr, CC string
	RestoreWarning               bool
	Color                        int
	Active, Ready                bool
	Online, Total                int
	Rate                         string
}

var mu sync.Mutex
var view = View{Status: "已关闭", IP: "—"}
var current *pool
var reason string

func snapshot() View {
	mu.Lock()
	defer mu.Unlock()
	v := view
	v.Server = selectedServer
	v.Language = currentLanguage()
	if current != nil {
		v.Online = current.online()
		var rx, tx float64
		for _, w := range current.workers {
			if w.ready && w.stats != nil {
				rx += w.stats.rx
				tx += w.stats.tx
			}
			if v.Online == 0 && (w.retries > 0 || !w.retryAt.IsZero()) {
				v.Status = "等待重连"
				v.IP = "—"
				v.Ready = false
			}
		}
		v.Rate = fmt.Sprintf("↓ %s   ↑ %s", rate(rx), rate(tx))
		if v.Online < v.Total {
			v.Color = 1
		}
	}
	return v
}
func (v View) label(i int) (string, bool) {
	tr := v.Language.text
	switch i {
	case langAuto, langChinese, langEnglish:
		selected := v.Language.Mode == languageModes[i-langAuto]
		prefix := "    "
		if selected {
			prefix = "✓ "
		}
		return prefix + tr("语言") + " · " + tr(titles[i]), !selected
	case ccDefault, ccCubic, ccBBR:
		n := i - ccDefault
		prefix := "    "
		if ccIndex(v.CC) == n {
			prefix = "✓ "
		}
		return prefix + tr("拥塞控制") + " · " + tr(ccLabels[n]), ccIndex(v.CC) != n
	case info:
		if v.Server != "" {
			return "FoxTunnel  ·  " + v.Server + "  ·  " + tr(v.Status), false
		}
		return "FoxTunnel  ·  " + tr(v.Status), false
	case ipLine:
		return tr("出口 IP") + "   " + v.IP, false
	case endpoint:
		return "SOCKS5   " + v.Addr, false
	case monitor:
		if v.Rate != "" {
			return v.Rate + "   ·   " + tr("详情"), true
		}
		return tr(titles[i]), true
	case poolStatus:
		c := Config{Tunnels: v.Total}
		if v.Language.Code == "en" {
			return fmt.Sprintf("%s  ·  Tunnels %d/%d", tr(c.mode()), v.Online, c.count()), true
		}
		return fmt.Sprintf("%s模式  ·  隧道 %d/%d", c.mode(), v.Online, c.count()), true
	case start:
		return tr(titles[i]), !v.Active
	case stop:
		return tr(titles[i]), v.Active
	case refresh:
		return tr(titles[i]), v.Ready
	}
	return tr(titles[i]), true
}
func fail(msg string) { reason = msg; view.Status = "连接失败 · 查看设置"; view.Color = 1 }
func connect() {
	mu.Lock()
	defer mu.Unlock()
	if current != nil {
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
	ctx, cancel := context.WithCancel(context.Background())
	if c.Password {
		c.session = &passwordSession{}
	}
	p := &pool{cfg: c, listener: l, ctx: ctx, cancel: cancel, done: make(chan struct{}), available: make(chan struct{})}
	for range c.count() {
		p.workers = append(p.workers, &worker{})
	}
	current = p
	reason = ""
	view = View{CC: c.CC, Status: "连接中", Addr: c.addr(), IP: "—", Active: true, Color: 1, Total: c.count()}
	go p.run()
}
func check(p *pool) {
	mu.Lock()
	if p == nil || current != p || p.checking || p.ctx.Err() != nil || p.online() == 0 {
		mu.Unlock()
		return
	}
	p.checking = true
	view.Status = "检测中"
	view.IP = "—"
	view.Color = 1
	view.Ready = false
	mu.Unlock()
	result, problem := probe(p.ctx, p.cfg)
	mu.Lock()
	defer mu.Unlock()
	p.checking = false
	if current != p || p.ctx.Err() != nil {
		return
	}
	view.Ready = true
	if result == "" {
		view.Status = problem
		return
	}
	view.IP = result + "   " + time.Now().Format("15:04:05")
	if p.cfg.Expected != "" && result != p.cfg.Expected {
		view.Status = "出口不符"
		return
	}
	view.Status = "已连接"
	view.Color = 2
}
func disconnect() {
	mu.Lock()
	p := current
	if p == nil {
		mu.Unlock()
		return
	}
	p.cancel()
	mu.Unlock()
	<-p.done
}
func action(i int) {
	if i >= langAuto && i <= langEnglish {
		if err := setLanguage(languageModes[i-langAuto]); err != nil {
			alert(err.Error())
		}
		return
	}
	if i >= ccDefault && i <= ccBBR {
		if err := changeCC(ccModes[i-ccDefault]); err != nil {
			alert(err.Error())
		}
		return
	}
	if i == start || i == stop || i == quit {
		actions.Lock()
		defer actions.Unlock()
	}
	switch i {
	case start:
		if c, e := load(); e != nil || c.Host == "" {
			go openSettings()
		} else {
			connect()
		}
	case stop:
		disconnect()
	case refresh:
		mu.Lock()
		p := current
		mu.Unlock()
		check(p)
	case browser:
		if err := openURL("https://checkip.amazonaws.com/", true); err != nil {
			alert("无法打开 Firefox，请检查是否已安装。")
		}
	case monitor:
		openMonitor()
	case settings, poolStatus:
		openSettings()
	case quit:
		stopForExit()
		os.Exit(0)
	}
}
func main() {
	loadLanguage()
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
	go followSystemLanguage()
	go func() {
		for {
			c, e := lock.Accept()
			if e != nil {
				return
			}
			c.Close()
		}
	}()
	book, e := loadBook()
	c := book.Config
	selectedServer = book.Name
	view.Addr = c.addr()
	view.Total = c.count()
	view.CC = c.CC
	if e != nil || c.Host == "" {
		view.Status = "请配置连接"
		go openSettings()
	} else if len(os.Args) == 2 && os.Args[1] == "--connect" {
		connect()
	}
	runTray()
	disconnect()
}
