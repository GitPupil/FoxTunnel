package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed language.html
var languageTemplate string

type Language struct {
	Mode string
	Code string
}

var languagePath = filepath.Join(dir, "language.txt")
var languageMu sync.RWMutex
var language = Language{"auto", "zh-CN"}
var languageModes = [...]string{"auto", "zh-CN", "en"}

func firstAppleLanguage(list string) string {
	first, _, _ := strings.Cut(list, ",")
	return strings.Trim(first, "() \t\r\n\"")
}
func resolveLanguage(mode, system string) Language {
	if mode == "en" || mode == "zh-CN" {
		return Language{mode, mode}
	}
	system = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(system), "_", "-"))
	if system == "zh" || strings.HasPrefix(system, "zh-") {
		return Language{"auto", "zh-CN"}
	}
	return Language{"auto", "en"}
}
func loadLanguage() {
	b, _ := os.ReadFile(languagePath)
	languageMu.Lock()
	defer languageMu.Unlock()
	language = resolveLanguage(strings.TrimSpace(string(b)), systemLanguage())
}

// System preferences may change while FoxTunnel stays open. Never replace
// a manual choice made while the OS query was in progress.
func followSystemLanguage() {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for range t.C {
		if currentLanguage().Mode != "auto" {
			continue
		}
		next := resolveLanguage("auto", systemLanguage())
		languageMu.Lock()
		if language.Mode == "auto" {
			language = next
		}
		languageMu.Unlock()
	}
}
func currentLanguage() Language {
	languageMu.RLock()
	defer languageMu.RUnlock()
	return language
}
func setLanguage(mode string) error {
	if mode != "auto" && mode != "zh-CN" && mode != "en" {
		return errors.New("未知界面语言")
	}
	system := ""
	if mode == "auto" {
		system = systemLanguage()
	}
	languageMu.Lock()
	defer languageMu.Unlock()
	if err := write(languagePath, []byte(mode+"\n")); err != nil {
		return err
	}
	language = resolveLanguage(mode, system)
	return nil
}

// The language endpoint shares the random page URL and same-origin checks.
// Saving a preference never submits the connection form or restarts SSH.
func serveLanguage(w http.ResponseWriter, r *http.Request, origin string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case "POST":
		if r.Header.Get("Origin") != origin {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 128)
		if r.ParseForm() != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := setLanguage(r.PostForm.Get("language")); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	case "GET":
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	json.NewEncoder(w).Encode(currentLanguage())
}

func (l Language) text(s string) string {
	if l.Code == "en" {
		return english(s)
	}
	return s
}

// Keep diagnostic details from OpenSSH and the OS untouched.
func english(s string) string {
	if v, ok := translations[s]; ok {
		return v
	}
	if a, b, ok := strings.Cut(s, "\n"); ok {
		return english(a) + "\n" + english(b)
	}
	if rest, ok := strings.CutPrefix(s, "未保存 · "); ok {
		return "Not saved · " + english(rest)
	}
	if a, b, ok := strings.Cut(s, "。"); ok {
		if tr, ok := translations[a+"。"]; ok {
			return strings.TrimSpace(tr + " " + b)
		}
	}
	return s
}

var translations = map[string]string{
	"出口 IP 查询已关闭":        "Exit IP checks off",
	"隧道就绪 · 未查询出口":       "Tunnel ready · Exit IP unchecked",
	"服务器列表格式错误":          "Server list is invalid. Check your configuration file.",
	"请缩短服务器名称并移除控制字符":    "Shorten the server name and remove control characters.",
	"服务器名称已存在，请换一个名称":    "That server name is already in use. Choose another name.",
	"服务器列表已更新，请重新打开设置":   "Server list changed. Reopen settings.",
	"请先切换到其他服务器":         "Switch to a different server first.",
	"请先关闭代理再切换服务器":       "Stop the proxy before switching servers.",
	"无法保存服务器列表":          "Could not save the server list.",
	"取消":                 "Cancel",
	"密码登录需要用户名，请勿同时指定私钥": "Enter a username and leave the private key blank for password login.",
	"好": "OK", "标准": "Standard", "均衡": "Balanced", "高速": "High speed", "自定义": "Custom",
	"未知界面语言": "Unknown interface language", "未知拥塞控制模式": "Unknown congestion control mode",
	"隧道数量必须为 1 至 16":                  "Use between 1 and 16 tunnels.",
	"请检查服务器地址和用户名":                    "Check the server address and username.",
	"端口超出范围或本机端口 47183 已保留":           "Invalid port. Local port 47183 is reserved.",
	"请检查预期出口 IP":                      "Check the expected exit IP.",
	"私钥路径无效或无法访问，请选择本机文件或使用 ~/.ssh/…": "Invalid or inaccessible private key path. Choose a local file or use ~/.ssh/…",
	"隧道运行中 · 出口检测失败":                  "Tunnel active · Exit check failed",
	"隧道运行中 · 出口检测超时":                  "Tunnel active · Exit check timed out",
	"出口 IP   —":                       "Exit IP   —", "隧道": "Tunnels", "实时网速与负载": "Live traffic and load",
	"跟随服务器默认配置": "Server default", "开启代理": "Start proxy", "关闭代理": "Stop proxy",
	"刷新出口 IP": "Refresh exit IP", "用 Firefox 查看实际出口": "Check exit IP in Firefox",
	"连接与 Firefox 设置…": "Connection and Firefox settings…", "退出并关闭代理": "Stop proxy and quit",
	"已关闭": "Off", "等待重连": "Waiting to reconnect", "拥塞控制": "Congestion control",
	"出口 IP": "Exit IP", "详情": "Details", "连接失败 · 查看设置": "Connection failed · Check settings",
	"请先保存连接设置": "Save your connection settings first.", "本机端口已占用": "Local port already in use.",
	"连接中": "Connecting", "检测中": "Checking exit IP", "出口不符": "Exit IP mismatch", "已连接": "Connected",
	"无法打开 Firefox，请检查是否已安装。": "Could not open Firefox. Check that it is installed.",
	"程序已运行或本机端口 47183 被占用。":  "FoxTunnel is already running or local port 47183 is in use.",
	"请配置连接": "Configure a connection",
	"服务器默认值已恢复，临时模块仍在使用，未强制卸载":                 "Server default restored. The temporary module remains in use and was left loaded.",
	"未收到完整恢复确认，请核对服务器拥塞控制设置":                   "Restoration unconfirmed. Check the server congestion control setting.",
	"恢复确认超时，请核对服务器拥塞控制设置":                      "Restore confirmation timed out. Check the server congestion control setting.",
	"服务器已有 FoxTunnel 拥塞控制会话":                   "Another FoxTunnel session is managing congestion control on this server.",
	"没有调整服务器拥塞控制的权限":                           "Permission denied when changing server congestion control.",
	"无法启动拥塞控制，请检查 SSH、Linux 权限、Python 3 和内核模块": "Cannot start congestion control. Check SSH, Linux permissions, Python 3 and kernel modules.",
	"无法安全应用拥塞控制，服务器设置可能已改变":                    "Cannot safely change congestion control. The server settings may have changed.",
	"无法确认服务器默认算法已恢复":                           "Could not confirm restoration of the default algorithm.",
	"拥塞控制会话中断，服务器将在心跳超时后尝试恢复":                  "Control session lost. The server will attempt recovery after the heartbeat timeout.",
	"恢复未确认，已停止自动切换，请查看设置":                      "Restoration unconfirmed. Switching stopped. Check settings.",
	"在线": "Online", "检查配置": "Check settings", "重连中": "Reconnecting",
	"SSH 启动失败。": "SSH failed to start.", "SSH 启动超时。": "SSH startup timed out.",
	"无法核实隧道算法，请检查远端 ss 和 SSH 权限。": "Cannot verify tunnel algorithm. Check remote ss and SSH permissions.",
	"SSH 已退出。": "SSH exited.", "SSH 已断开。": "SSH disconnected.",
	"SSH 已断开 · 查看设置": "SSH disconnected · Check settings", "拥塞控制异常 · 查看设置": "Congestion control error · Check settings",
	"保留了原有 user.js，请在 Firefox 中手动配置": "Existing user.js preserved. Configure Firefox manually.",
	"已有其他 PAC 文件":                    "A different PAC file already exists.",
	"请填写本机端口":                        "Enter a local port.", "请检查 SSH 端口": "Check the SSH port.",
	"请选择 1 至 16 条隧道": "Select 1 to 16 tunnels.", "请先关闭代理，再更改连接参数": "Stop the proxy before changing connection settings.",
	"设置已保存。请从托盘或菜单栏开启代理。": "Settings saved. Start the proxy from the tray or menu bar.",
	"未知代理模式": "Unknown proxy mode.", "请先打开一次 Firefox 并选择配置": "Start Firefox once, then select a profile.",
	"已保存。请完全退出 Firefox 再打开一次，之后可直接从托盘切换。": "Saved. Quit Firefox completely and reopen it once. You can then switch from the tray.",
	"更改端口时请同时选择启用 Firefox 自动切换":           "Enable Firefox automatic switching when changing the port.",
	"跟随系统": "System default", "语言": "Language",
}
