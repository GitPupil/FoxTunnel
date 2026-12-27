package app

import (
	"context"
	"encoding/base64"
	"os/exec"
	"runtime"
	"time"

	assets "foxtunnel"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func systemLanguage() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	if err == nil {
		return firstAppleLanguage(string(out))
	}
	return "en"
}
func init()                { runtime.LockOSThread() }
func tool(s string) string { return "/usr/bin/" + s }
func hide(c *exec.Cmd)     {}
func openURL(url string, firefox bool) error {
	if firefox {
		return exec.Command("/usr/bin/open", "-a", "Firefox", url).Run()
	}
	return exec.Command("/usr/bin/open", url).Run()
}
func alert(s string) {
	s = currentLanguage().text(s)
	exec.Command("/usr/bin/osascript", "-e", `on run argv
 display dialog (item 1 of argv) with title "FoxTunnel" buttons {(item 2 of argv)}
 end run`, "--", s, currentLanguage().text("好")).Run()
}

var sel = objc.RegisterName

func cls(s string) objc.ID { return objc.ID(objc.GetClass(s)) }
func str(s string) objc.ID { return cls("NSString").Send(sel("stringWithUTF8String:"), s) }

var items []objc.ID
var button objc.ID
var last = View{Color: -1}
var statusImages = map[string]objc.ID{}

// Cocoa copies the PNG bytes. Keep one NSImage per state for the tray lifetime.
func statusImage(state string) objc.ID {
	if img := statusImages[state]; img != 0 {
		return img
	}
	encoded := base64.StdEncoding.EncodeToString(assets.TrayIcon(state))
	data := cls("NSData").Send(sel("alloc")).Send(sel("initWithBase64EncodedString:options:"), str(encoded), uintptr(0))
	img := cls("NSImage").Send(sel("alloc")).Send(sel("initWithData:"), data)
	data.Send(sel("release"))
	if img != 0 {
		img.Send(sel("setSize:"), struct{ Width, Height float64 }{18, 18})
		img.Send(sel("setTemplate:"), false)
		statusImages[state] = img
	}
	return img
}

func tick(_ objc.ID, _ objc.SEL, _ objc.ID) {
	v := snapshot()
	if last == v {
		return
	}
	last = v
	if image := statusImage(v.trayState()); image != 0 {
		button.Send(sel("setImage:"), image)
	} else {
		button.Send(sel("setTitle:"), str("SSH"))
	}
	button.Send(sel("setAccessibilityLabel:"), str("FoxTunnel · "+v.Language.text(v.Status)))
	button.Send(sel("setToolTip:"), str(v.Language.text(v.Status)+"  "+v.IP))
	for i, item := range items {
		label, on := v.label(i)
		item.Send(sel("setTitle:"), str(label))
		item.Send(sel("setEnabled:"), on)
	}
}
func clicked(_ objc.ID, _ objc.SEL, sender objc.ID) {
	i := int(sender.Send(sel("tag")))
	go action(i)
}
func runTray() {
	if _, e := purego.Dlopen("/System/Library/Frameworks/Cocoa.framework/Cocoa", purego.RTLD_GLOBAL|purego.RTLD_LAZY); e != nil {
		panic(e)
	}
	pool := cls("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	app := cls("NSApplication").Send(sel("sharedApplication"))
	app.Send(sel("setActivationPolicy:"), 1)
	class, e := objc.RegisterClass("AliyunMenuController", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("updateStatus:"), Fn: tick}, {Cmd: sel("chooseItem:"), Fn: clicked},
	})
	if e != nil {
		panic(e)
	}
	target := objc.ID(class).Send(sel("new"))
	bar := cls("NSStatusBar").Send(sel("systemStatusBar"))
	status := bar.Send(sel("statusItemWithLength:"), float64(-1))
	status.Send(sel("retain"))
	button = status.Send(sel("button"))
	menu := cls("NSMenu").Send(sel("new"))
	menu.Send(sel("setAutoenablesItems:"), false)
	for i, title := range titles {
		if i == langAuto || i == ccDefault || i == start || i == settings || i == quit {
			menu.Send(sel("addItem:"), cls("NSMenuItem").Send(sel("separatorItem")))
		}
		item := menu.Send(sel("addItemWithTitle:action:keyEquivalent:"), str(currentLanguage().text(title)), sel("chooseItem:"), str(""))
		item.Send(sel("setTarget:"), target)
		item.Send(sel("setTag:"), i)
		items = append(items, item)
	}
	status.Send(sel("setMenu:"), menu)
	tick(0, 0, 0)
	cls("NSTimer").Send(sel("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"), 0.35, target, sel("updateStatus:"), objc.ID(0), true)
	app.Send(sel("run"))
}
