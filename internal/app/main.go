package app

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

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
	IPAllowed                    bool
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
	v.IPAllowed = privacy.allowed()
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
		if !v.IPAllowed {
			return tr("出口 IP 查询已关闭"), false
		}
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
	case browser:
		return tr(titles[i]), v.IPAllowed
	case refresh:
		return tr(titles[i]), v.Ready && v.IPAllowed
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
func setExitResult(p *pool, result string) {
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
		if !snapshot().IPAllowed {
			return
		}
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

// Run starts the desktop application and owns its tray event loop.
func Run() {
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
	privacy = readPrivacy()
	book, e := loadBook()
	c := book.Config
	selectedServer = book.Name
	view.Addr = c.addr()
	view.Total = c.count()
	view.CC = c.CC
	if e != nil || c.Host == "" {
		view.Status = "请配置连接"
		go openSettings()
	} else {
		migrateLegacyFirefox(profiles(ffroot()), c.Port)
		if !privacy.valid() {
			go openSettings()
		}
		if len(os.Args) == 2 && os.Args[1] == "--connect" {
			connect()
		}
	}
	runTray()
	disconnect()
}
