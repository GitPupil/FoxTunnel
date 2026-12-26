package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Keep the active connection at the top level for existing installations.
// Inactive entries never carry a password session or a separate Firefox port.
type serverEntry struct {
	ID   string
	Name string
	Config
}
type serverBook struct {
	serverEntry
	Others   []serverEntry `json:",omitempty"`
	Revision string
}

func loadBook() (serverBook, error) {
	b := serverBook{serverEntry: serverEntry{ID: "default", Config: Config{Port: 1080}}}
	data, err := readConnection(configPath, filepath.Join(base, "AliyunTray", "connection.json"))
	if err != nil {
		return b, err
	}
	if err = json.Unmarshal(data, &b); err != nil {
		return b, err
	}
	if b.Name == "" {
		b.Name = b.Host
	}
	seen := map[string]bool{b.ID: true}
	for i := range b.Others {
		e := &b.Others[i]
		if e.ID == "" || seen[e.ID] {
			return b, errors.New("服务器列表格式错误")
		}
		seen[e.ID] = true
		e.Port = b.Port
	}
	return b, nil
}

func (b *serverBook) encode() ([]byte, error) {
	b.Revision = rand.Text()
	for i := range b.Others {
		b.Others[i].Port = b.Port
	}
	return json.MarshalIndent(b, "", "  ")
}
func (b *serverBook) persist() error {
	data, err := b.encode()
	if err != nil {
		return err
	}
	return write(configPath, data)
}
func (b serverBook) entries() []serverEntry {
	if b.Host == "" {
		return nil
	}
	return append([]serverEntry{b.serverEntry}, b.Others...)
}
func (b serverBook) nameFor(id, name, host string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = host
	}
	if utf8.RuneCountInString(name) > 128 || strings.ContainsFunc(name, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) {
		return "", errors.New("请缩短服务器名称并移除控制字符")
	}
	for _, e := range b.entries() {
		if e.ID != id && strings.EqualFold(name, e.Name) {
			return "", errors.New("服务器名称已存在，请换一个名称")
		}
	}
	return name, nil
}

var staleBook = errors.New("服务器列表已更新，请重新打开设置")
var selectedServer string // protected by mu

func updateServer(r *http.Request) (string, error) {
	actions.Lock()
	defer actions.Unlock()
	mu.Lock()
	defer mu.Unlock()
	b, err := loadBook()
	if err != nil || b.Host == "" || b.Revision != r.PostFormValue("revision") {
		return "", staleBook
	}
	id := r.PostFormValue("serverID")
	if id == b.ID {
		return "", errors.New("请先切换到其他服务器")
	}
	index := -1
	for i := range b.Others {
		if b.Others[i].ID == id {
			index = i
			break
		}
	}
	if id != "" && index < 0 {
		return "", staleBook
	}
	op := r.PostFormValue("operation")
	switch op {
	case "store":
		c, err := formConfig(r)
		if err != nil {
			return "", err
		}
		c.Port = b.Port
		name, err := b.nameFor(id, r.PostFormValue("serverName"), c.Host)
		if err != nil {
			return "", err
		}
		if index < 0 {
			id = rand.Text()
			b.Others = append(b.Others, serverEntry{ID: id, Name: name, Config: c})
		} else {
			b.Others[index] = serverEntry{ID: id, Name: name, Config: c}
		}
	case "switch":
		if index < 0 {
			return "", staleBook
		}
		if current != nil {
			return "", errors.New("请先关闭代理再切换服务器")
		}
		if view.RestoreWarning {
			return "", errors.New("恢复未确认，已停止自动切换，请查看设置")
		}
		if err = b.Others[index].validate(); err != nil {
			return "", err
		}
		b.serverEntry, b.Others[index] = b.Others[index], b.serverEntry
	case "delete":
		if index < 0 {
			return "", staleBook
		}
		b.Others = append(b.Others[:index], b.Others[index+1:]...)
		id = b.ID
	default:
		return "", staleBook
	}
	if err = b.persist(); err != nil {
		return "", errors.New("无法保存服务器列表")
	}
	selectedServer = b.Name
	if op == "switch" {
		view = View{CC: b.CC, Status: "已关闭", Addr: b.addr(), IP: "—", Total: b.count()}
		reason = ""
	}
	return id, nil
}

func serveServers(w http.ResponseWriter, r *http.Request, origin string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	if r.Method != "POST" || r.Header.Get("Origin") != origin {
		w.WriteHeader(403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if r.ParseForm() != nil {
		w.WriteHeader(400)
		return
	}
	id, err := updateServer(r)
	if err != nil {
		json.NewEncoder(w).Encode(checkResult{Status: "invalid", ZH: err.Error(), EN: english(err.Error())})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"ID": id})
}
