package main

import (
	"bytes"
	"encoding/binary"
	tray "github.com/energye/systray"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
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
func icon(n int) []byte {
	col := []color.RGBA{{99, 121, 146, 255}, {228, 141, 16, 255}, {4, 161, 112, 255}}[n]
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for x := 0; x < 32; x++ {
		for y := 0; y < 32; y++ {
			a, b := math.Abs(float64(x)-15.5), float64(y)-15.5
			r := math.Hypot(a, b)
			if r < 15.8 {
				img.Set(x, y, col)
			}
			if (a < 1.7 && y >= 4 && y <= 16) || (r < 11 && r > 7.5 && (a > 4 || b > 0)) {
				img.Set(x, y, color.White)
			}
		}
	}
	var data, ico bytes.Buffer
	png.Encode(&data, img)
	ico.Write([]byte{0, 0, 1, 0, 1, 0, 32, 32, 0, 0, 1, 0, 32, 0})
	binary.Write(&ico, binary.LittleEndian, uint32(data.Len()))
	binary.Write(&ico, binary.LittleEndian, uint32(22))
	ico.Write(data.Bytes())
	return ico.Bytes()
}
func runTray() {
	tray.Run(func() {
		tray.SetOnClick(func(m tray.IMenu) { m.ShowMenu() })
		tray.SetIcon(icon(0))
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
				if v.Color != last.Color {
					tray.SetIcon(icon(v.Color))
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
