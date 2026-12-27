package app

import (
	"crypto/rand"
	"encoding/base64"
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

	assets "foxtunnel"
)

// The notice uses only headings, paragraphs and lists. Keep all text escaped
// by html/template and use the same source as the downloadable archives.
func noticeBlocks() []string {
	return strings.Split(strings.TrimSpace(strings.ReplaceAll(assets.Disclaimer, "\r\n", "\n")), "\n\n")
}

// Only the embedded project asset is allowed in this data URL.
var logoURL = template.URL("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(assets.Logo))
var languageFuncs = template.FuncMap{"logo": func() template.URL { return logoURL }, "language": currentLanguage, "english": english}
var form = template.Must(template.New("settings").Funcs(languageFuncs).Funcs(template.FuncMap{
	"noticeBlocks": noticeBlocks,
	"starts":       strings.HasPrefix,
	"strip":        strings.TrimPrefix,
	"lines":        func(s string) []string { return strings.Split(s, "\n") },
	"options":      func() []int { return []int{1, 4, 8, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16} },
	"mode":         func(n int) string { return Config{Tunnels: n}.mode() },
	"count":        func(c Config) int { return c.count() },
}).Parse(assets.Settings + assets.Language + assets.Privacy))

type Profile struct {
	Name, Path string
	Managed    bool
	Strict     bool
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
		strict := strictPort(string(data)) != 0
		managed = managed || strict
		item := Profile{section["Name"], p, managed, strict}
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
	return data == want || data == legacyName(want)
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
	mode := "manual"
	if auto {
		mode = "auto"
	}
	return applyFirefox(p, port, mode)
}
func applyFirefox(p string, port int, mode string) error {
	auto := mode == "auto"
	path := filepath.Join(p, "user.js")
	old, e := os.ReadFile(path)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	var prevPort int
	if _, suffix, found := strings.Cut(string(old), "network.proxy.socks_port\", "); found {
		fmt.Sscanf(suffix, "%d", &prevPort)
	}
	if e == nil && strictPort(string(old)) == 0 && !matchesPrefs(string(old), prefs(p, true)) && !matchesPrefs(string(old), prefs(p, false)) && !matchesPrefs(string(old), manual(p, prevPort)) {
		return errors.New("保留了原有 user.js，请在 Firefox 中手动配置")
	}
	if mode == "strict" {
		return write(path, []byte(strictPrefs(port)))
	}
	target := filepath.Join(p, "FoxTunnel.pac")
	previous, err := os.ReadFile(target)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil && !ownedPAC(previous) {
		return errors.New("已有其他 PAC 文件")
	}
	if auto {
		if e = write(target, []byte(pacData(port))); e != nil {
			return e
		}
	}
	if !auto {
		return write(path, []byte(manual(p, port)))
	}
	return write(path, []byte(prefs(p, true)))
}
func formConfig(r *http.Request) (Config, error) {
	val := func(k string) string { return strings.TrimSpace(r.PostFormValue(k)) }
	port, e := strconv.Atoi(val("port"))
	if e != nil {
		return Config{}, errors.New("请填写本机端口")
	}
	sshPort := 0
	if val("ssh") != "" {
		sshPort, e = strconv.Atoi(val("ssh"))
		if e != nil || sshPort < 1 {
			return Config{}, errors.New("请检查 SSH 端口")
		}
	}
	count, err := strconv.Atoi(val("tunnels"))
	if err != nil || count < 1 || count > 16 {
		return Config{}, errors.New("请选择 1 至 16 条隧道")
	}
	c := Config{CC: val("cc"), Host: val("host"), User: val("user"), Key: val("key"), Expected: val("expected"), SSHPort: sshPort, Port: port, Tunnels: count}
	if val("auth") == "password" {
		c.Password = true
		c.Key = ""
	}
	if e = c.validate(); e != nil {
		return Config{}, e
	}
	return c, nil
}
func save(r *http.Request, ps []Profile) (string, error) {
	actions.Lock()
	defer actions.Unlock()
	mu.Lock()
	defer mu.Unlock()
	val := func(k string) string { return strings.TrimSpace(r.PostFormValue(k)) }
	c, e := formConfig(r)
	if e != nil {
		return "", e
	}
	book, readErr := loadBook()
	if readErr != nil && !os.IsNotExist(readErr) {
		return "", errors.New("服务器列表格式错误")
	}
	if r.PostForm.Has("revision") && (val("revision") != book.Revision || val("serverID") != book.ID) {
		return "", staleBook
	}
	name, err := book.nameFor(book.ID, val("serverName"), c.Host)
	if err != nil {
		return "", err
	}
	old := book.Config
	old.Tunnels = old.count()
	if current != nil && old != c {
		return "", errors.New("请先关闭代理，再更改连接参数")
	}
	if current == nil && freePort(c.Port) != c.Port {
		return "", errors.New("本机端口已占用")
	}
	note := "设置已保存。请从托盘或菜单栏开启代理。"
	if val("mode") != "" {
		if val("mode") != "auto" && val("mode") != "manual" && val("mode") != "strict" {
			return "", errors.New("未知代理模式")
		}
		n, err := strconv.Atoi(val("profile"))
		if err != nil || n < 0 || n >= len(ps) {
			return "", errors.New("请先打开一次 Firefox 并选择配置")
		}
		if e = applyFirefox(ps[n].Path, c.Port, val("mode")); e != nil {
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
	book.Name = name
	book.Config = c
	if e = book.persist(); e != nil {
		return "", e
	}
	selectedServer = book.Name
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
	var setup setupSession
	server := &http.Server{ReadTimeout: 5 * time.Second, WriteTimeout: 100 * time.Second, MaxHeaderBytes: 16384}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !monitorOnly && r.Host == host && r.URL.Path == path+"/privacy" {
			servePrivacy(w, r, origin)
			return
		}
		if !monitorOnly && r.Host == host && r.URL.Path == path+"/servers" {
			serveServers(w, r, origin)
			return
		}
		if !monitorOnly && r.Host == host && (r.URL.Path == path+"/browse" || r.URL.Path == path+"/check" || r.URL.Path == path+"/diagnose" || r.URL.Path == path+"/repair" || r.URL.Path == path+"/port") {
			setup.serve(w, r, origin, strings.TrimPrefix(r.URL.Path, path+"/"))
			return
		}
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
				w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src data:; connect-src 'self'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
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
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src data:; connect-src 'self'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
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
			if !r.PostForm.Has("revision") || !r.PostForm.Has("serverID") {
				http.Error(w, "Reopen settings", 409)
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
		book, _ := loadBook()
		c := book.Config
		msg := reason
		choices := privacy
		mu.Unlock()
		first := c.Host == ""
		if first {
			c.Tunnels = 4
			if n := freePort(c.Port); n != 0 {
				c.Port = n
			}
		}
		if strings.HasPrefix(note, "未保存") && r.PostFormValue("serverID") == book.ID && r.PostFormValue("revision") == book.Revision {
			book.Name = r.PostFormValue("serverName")
			if submitted, err := formConfig(r); err == nil {
				c = submitted
			}
		}
		// Keep submission indices stable, but refresh mode labels after each save.
		displayed := append([]Profile(nil), ps...)
		for i, p := range displayed {
			data, _ := os.ReadFile(filepath.Join(p.Path, "user.js"))
			displayed[i].Strict = strictPort(string(data)) != 0
			displayed[i].Managed = displayed[i].Strict || matchesPrefs(string(data), prefs(p.Path, true))
		}
		form.Execute(w, map[string]any{"Privacy": choices, "PrivacyPolicy": assets.PrivacyPolicy, "Notice": !choices.valid(), "Entries": book.entries(), "ServerID": book.ID, "ServerName": book.Name, "Revision": book.Revision, "First": first, "Nonce": nonce, "Config": c, "Profiles": displayed, "Note": note, "Error": msg})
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
