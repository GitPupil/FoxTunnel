// Test-only extension in a disposable vendor directory.
package systray

import (
	"syscall"
	"unsafe"
)

func InspectIcon(data []byte) {
	path, err := iconBytesToFilePath(data)
	if err != nil {
		panic(err)
	}
	wt.muLoadedImages.RLock()
	want := wt.loadedImages[path]
	wt.muLoadedImages.RUnlock()
	wt.muNID.Lock()
	defer wt.muNID.Unlock()
	if want == 0 || wt.nid.Icon != want {
		panic("Win32 tray icon mismatch")
	}
}

func Inspect(item *MenuItem, want string, enabled bool) {
	user := syscall.NewLazyDLL("user32.dll")
	var buf [256]uint16
	menu := uintptr(wt.menus[0])
	user.NewProc("GetMenuStringW").Call(menu, uintptr(item.id), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	flags, _, _ := user.NewProc("GetMenuState").Call(menu, uintptr(item.id), 0)
	if syscall.UTF16ToString(buf[:]) != want || (flags&3 == 0) != enabled {
		panic("Win32 menu mismatch: " + want)
	}
}

func Invoke(item *MenuItem) {
	ok, _, err := syscall.NewLazyDLL("user32.dll").NewProc("PostMessageW").Call(uintptr(wt.window), 0x111, uintptr(item.id), 0)
	if ok == 0 {
		panic(err)
	}
}
