package app

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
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

// Split before cleaning so a parent component cannot disappear during expansion.
// Absolute keys may live outside the home directory on a user-selected drive.
func keyLocation(raw string) (root, name string) {
	if strings.ContainsAny(raw, "\x00\r\n%") || strings.Contains(raw, "${") {
		return "", "" // SSH can expand tokens after validation.
	}
	path := filepath.FromSlash(raw)
	sep := string(filepath.Separator)
	switch {
	case strings.HasPrefix(raw, "~/"):
		root, name = home, path[2:]
	case !filepath.IsAbs(path):
		return "", ""
	case filepath.Separator == '/':
		root, name = "/", path[1:]
	default:
		// Only drive-letter paths, never UNC shares or device namespaces.
		drive := filepath.VolumeName(path)
		if len(drive) != 2 || drive[1] != ':' || len(path) < 3 {
			return "", ""
		}
		const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
		i := strings.IndexByte(letters, drive[0])
		if i < 0 {
			return "", ""
		}
		root, name = letters[i:i+1]+":"+sep, path[3:]
	}
	if !filepath.IsAbs(root) || !filepath.IsLocal(name) || strings.Contains(sep+name+sep, sep+".."+sep) {
		return "", ""
	}
	return root, filepath.Clean(name)
}

func (c Config) key() string {
	return filepath.Join(keyLocation(c.Key))
}

func regularKey(raw string) bool {
	root, name := keyLocation(raw)
	if name == "" {
		return false
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return false
	}
	defer dir.Close()
	info, err := dir.Stat(name)
	return err == nil && info.Mode().IsRegular()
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
	if c.Key != "" && !regularKey(c.Key) {
		return errors.New("私钥路径无效或无法访问，请选择本机文件或使用 ~/.ssh/…")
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
