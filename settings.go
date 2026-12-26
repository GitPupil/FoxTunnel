package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

//go:embed FoxTunnel.pac
var pac string

//go:embed DISCLAIMER.md
var disclaimer string

// The notice uses only headings, paragraphs and lists. Keep all text escaped
// by html/template and use the same source as the downloadable archives.
func noticeBlocks() []string {
	return strings.Split(strings.TrimSpace(strings.ReplaceAll(disclaimer, "\r\n", "\n")), "\n\n")
}

//go:embed settings.html
var page string
var languageFuncs = template.FuncMap{"language": currentLanguage, "english": english}
var form = template.Must(template.New("settings").Funcs(languageFuncs).Funcs(template.FuncMap{
	"noticeBlocks": noticeBlocks,
	"starts":       strings.HasPrefix,
	"strip":        strings.TrimPrefix,
	"lines":        func(s string) []string { return strings.Split(s, "\n") },
	"options":      func() []int { return []int{1, 4, 8, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16} },
	"mode":         func(n int) string { return Config{Tunnels: n}.mode() },
	"count":        func(c Config) int { return c.count() },
}).Parse(page + languageTemplate))

type Profile struct {
	Name, Path string
	Managed    bool
}

func profiles(root string) []Profile {
	b, _ := os.ReadFile(filepath.Join(root, "profiles.ini"))
	var list []Profile
	var section map[string]string
	commit := func() {
		if section == nil || section["Path"] == "" {
			return
		}
		p := filepath.FromSlash(section["Path"])
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		if _, e := os.Stat(filepath.Join(p, "prefs.js")); e != nil {
			return
		}
		data, _ := os.ReadFile(filepath.Join(p, "user.js"))
		managed := matchesPrefs(string(data), prefs(p, true))
		item := Profile{section["Name"], p, managed}
		if managed || section["Default"] == "1" {
			list = append([]Profile{item}, list...)
		} else {
			list = append(list, item)
		}
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			commit()
			section = nil
			if strings.HasPrefix(line, "[Profile") {
				section = map[string]string{}
			}
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && section != nil {
			section[k] = v
		}
	}
	commit()
	return list
}
func ffroot() string {
	if runtime.GOOS == "darwin" {
		return filepath.Join(base, "Firefox")
	}
	return filepath.Join(base, "Mozilla", "Firefox")
}
func matchesPrefs(data, want string) bool {
	return data == want || data == strings.ReplaceAll(want, "FoxTunnel", "AliyunTray")
}
func prefs(p string, auto bool) string {
	name := filepath.ToSlash(filepath.Join(p, "FoxTunnel.pac"))
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	u := url.URL{Scheme: "file", Path: name}
	mode, timeout, uri := 2, 0, u.String()
	if !auto {
		mode, timeout, uri = 1, 1800, ""
	}
	return fmt.Sprintf("// Managed by FoxTunnel for Firefox\r\nuser_pref(\"network.proxy.autoconfig_url\", %q);\r\nuser_pref(\"network.proxy.failover_timeout\", %d);\r\nuser_pref(\"network.proxy.socks_remote_dns\", true);\r\nuser_pref(\"network.proxy.type\", %d);\r\n", uri, timeout, mode)
}
func manual(p string, port int) string {
	return prefs(p, false) + fmt.Sprintf("user_pref(\"network.proxy.socks\", \"127.0.0.1\");\r\nuser_pref(\"network.proxy.socks_port\", %d);\r\nuser_pref(\"network.proxy.socks_version\", 5);\r\n", port)
}
func setFirefox(p string, port int, auto bool) error {
	path := filepath.Join(p, "user.js")
	old, e := os.ReadFile(path)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	var prevPort int
	if _, suffix, found := strings.Cut(string(old), "network.proxy.socks_port\", "); found {
		fmt.Sscanf(suffix, "%d", &prevPort)
	}
	if e == nil && !matchesPrefs(string(old), prefs(p, true)) && !matchesPrefs(string(old), prefs(p, false)) && !matchesPrefs(string(old), manual(p, prevPort)) {
		return errors.New("保留了原有 user.js，请在 Firefox 中手动配置")
	}
	target := filepath.Join(p, "FoxTunnel.pac")
	previous, err := os.ReadFile(target)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil {
		parts := strings.Split(string(previous), "127.0.0.1:")
		if len(parts) != 2 {
			return errors.New("已有其他 PAC 文件")
		}
		n, _, _ := strings.Cut(parts[1], ";")
		if _, err = strconv.Atoi(n); err != nil || strings.ReplaceAll(strings.Replace(string(previous), ":"+n+";", ":1080;", 1), "\r", "") != strings.ReplaceAll(pac, "\r", "") {
			return errors.New("已有其他 PAC 文件")
		}
	}
	if auto {
		if e = write(target, []byte(strings.Replace(pac, ":1080;", fmt.Sprintf(":%d;", port), 1))); e != nil {
			return e
		}
	}
	if !auto {
		return write(path, []byte(manual(p, port)))
	}
	return write(path, []byte(prefs(p, true)))
}
func save(r *http.Request, ps []Profile) (string, error) {
	actions.Lock()
	defer actions.Unlock()
	mu.Lock()
	defer mu.Unlock()
	val := func(k string) string { return strings.TrimSpace(r.PostFormValue(k)) }
	port, e := strconv.Atoi(val("port"))
	if e != nil {
		return "", errors.New("请填写本机端口")
	}
	sshPort := 0
	if val("ssh") != "" {
		sshPort, e = strconv.Atoi(val("ssh"))
		if e != nil || sshPort < 1 {
			return "", errors.New("请检查 SSH 端口")
		}
	}
	count, err := strconv.Atoi(val("tunnels"))
	if err != nil || count < 1 || count > 16 {
		return "", errors.New("请选择 1 至 16 条隧道")
	}
	c := Config{CC: val("cc"), Host: val("host"), User: val("user"), Key: val("key"), Expected: val("expected"), SSHPort: sshPort, Port: port, Tunnels: count}
	if e = c.validate(); e != nil {
		return "", e
	}
	old, _ := load()
	old.Tunnels = old.count()
	if current != nil && old != c {
		return "", errors.New("请先关闭代理，再更改连接参数")
	}
	note := "设置已保存。请从托盘或菜单栏开启代理。"
	if val("mode") != "" {
		if val("mode") != "auto" && val("mode") != "manual" {
			return "", errors.New("未知代理模式")
		}
		n, err := strconv.Atoi(val("profile"))
		if err != nil || n < 0 || n >= len(ps) {
			return "", errors.New("请先打开一次 Firefox 并选择配置")
		}
		if e = setFirefox(ps[n].Path, c.Port, val("mode") == "auto"); e != nil {
			return "", e
		}
		note = "已保存。请完全退出 Firefox 再打开一次，之后可直接从托盘切换。"
	} else if old.Port != c.Port {
		for _, p := range ps {
			if p.Managed {
				return "", errors.New("更改端口时请同时选择启用 Firefox 自动切换")
			}
		}
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	if e = write(configPath, b); e != nil {
		return "", e
	}
	if current == nil {
		view = View{CC: c.CC, Status: "已关闭", Addr: c.addr(), IP: "—", Total: c.count()}
		reason = ""
	}
	return note, nil
}
func openSettings() { openLocalPage(false) }
func openMonitor()  { openLocalPage(true) }
func openLocalPage(monitorOnly bool) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		alert(e.Error())
		return
	}
	defer l.Close()
	host := l.Addr().String()
	origin := "http://" + host
	path := "/" + rand.Text()
	var ps []Profile
	if !monitorOnly {
		ps = profiles(ffroot())
	}
	server := &http.Server{ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, MaxHeaderBytes: 16384}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == host && r.URL.Path == path+"/language" {
			serveLanguage(w, r, origin)
			return
		}
		if monitorOnly && r.Host == host && r.Method == "GET" {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			switch r.URL.Path {
			case path:
				nonce := rand.Text()
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
				dashboard.Execute(w, nonce)
			case path + "/data":
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(readings())
			default:
				http.NotFound(w, r)
			}
			return
		}
		if monitorOnly || r.Host != host || r.URL.Path != path {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "same-origin")
		nonce := rand.Text()
		w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		note := ""
		if r.Method == "POST" {
			if r.Header.Get("Origin") != origin {
				http.Error(w, "Forbidden", 403)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 8192)
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Bad request", 400)
				return
			}
			var err error
			note, err = save(r, ps)
			if err != nil {
				note = "未保存 · " + err.Error()
			}
		} else if r.Method != "GET" {
			http.Error(w, "Method", 405)
			return
		}
		mu.Lock()
		c, _ := load()
		msg := reason
		mu.Unlock()
		form.Execute(w, map[string]any{"Nonce": nonce, "Config": c, "Profiles": ps, "Note": note, "Error": msg})
	})
	lifetime := 10 * time.Minute
	if monitorOnly {
		lifetime = 2 * time.Hour
	}
	timer := time.AfterFunc(lifetime, func() { server.Close() })
	defer timer.Stop()
	go func() {
		if err := openURL(origin+path, false); err != nil {
			alert(err.Error())
			server.Close()
		}
	}()
	server.Serve(l)
}
