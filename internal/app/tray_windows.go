package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	assets "foxtunnel"
	tray "github.com/energye/systray"
)

func systemLanguage() string {
	// The low ten bits of LANGID identify the primary language.
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if id&0x3ff == 4 {
		return "zh-CN"
	}
	return "en"
}
func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func tool(s string) string {
	p := filepath.Join(os.Getenv("SystemRoot"), "System32")
	if s == "ssh" || s == "ssh-keyscan" {
		p = filepath.Join(p, "OpenSSH")
	}
	return filepath.Join(p, s+".exe")
}
func openURL(url string, firefox bool) error {
	c := exec.Command(tool("rundll32"), "url.dll,FileProtocolHandler", url)
	if firefox {
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
			if base == "" {
				continue
			}
			f := filepath.Join(base, "Mozilla Firefox", "firefox.exe")
			if _, err := os.Stat(f); err == nil {
				c = exec.Command(f, "-new-tab", url)
				return c.Run()
			}
		}
		return os.ErrNotExist
	}
	return c.Run()
}
func alert(s string) {
	s = currentLanguage().text(s)
	msg, _ := syscall.UTF16PtrFromString(s)
	title, _ := syscall.UTF16PtrFromString("FoxTunnel")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0)
}
func runTray() {
	tray.Run(func() {
		tray.SetOnClick(func(m tray.IMenu) { m.ShowMenu() })
		tray.SetIcon(assets.TrayIcon("off"))
		items := make([]*tray.MenuItem, len(titles))
		for i, t := range titles {
			if i == langAuto || i == ccDefault || i == start || i == settings || i == quit {
				tray.AddSeparator()
			}
			items[i] = tray.AddMenuItem(currentLanguage().text(t), "")
			items[i].Click(func() {
				go func() {
					if i == quit {
						actions.Lock()
						stopForExit()
						tray.Quit()
						actions.Unlock()
						return
					}
					action(i)
				}()
			})
		}
		last := View{Color: -1}
		for {
			v := snapshot()
			if v != last {
				if v.trayState() != last.trayState() {
					tray.SetIcon(assets.TrayIcon(v.trayState()))
				}
				tray.SetTooltip("FoxTunnel · " + v.Language.text(v.Status) + "  " + v.IP)
				for i, item := range items {
					label, on := v.label(i)
					item.SetTitle(label)
					if on {
						item.Enable()
					} else {
						item.Disable()
					}
				}
				last = v
			}
			time.Sleep(300 * time.Millisecond)
		}
	}, func() {})
}
