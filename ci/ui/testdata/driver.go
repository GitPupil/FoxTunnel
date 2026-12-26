// Compiled only in the temporary UI build. Never use the host's profiles.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func uiSetup() bool {
	if len(os.Args) == 3 && os.Args[1] == "stub" {
		// Only the SOCKS greeting is needed for startup and the local probe.
		l, e := net.Listen("tcp4", os.Args[2])
		must(e)
		time.AfterFunc(60*time.Second, func() { os.Exit(1) })
		for {
			c, e := l.Accept()
			must(e)
			c.SetDeadline(time.Now().Add(time.Second))
			var hello [3]byte
			if _, e = io.ReadFull(c, hello[:]); e == nil && hello == [3]byte{5, 1, 0} {
				c.Write([]byte{5, 0})
			}
			c.Close()
		}
	}
	if len(os.Args) != 3 || (os.Args[1] != "web" && os.Args[1] != "native") {
		panic("test mode required")
	}
	home = os.Args[2]
	base = filepath.Join(home, "profile")
	dir = filepath.Join(base, "FoxTunnel")
	configPath = filepath.Join(dir, "connection.json")
	languagePath = filepath.Join(dir, "language.txt")
	must(os.MkdirAll(dir, 0700))
	profile := filepath.Join(ffroot(), "demo")
	must(os.MkdirAll(profile, 0700))
	must(write(filepath.Join(profile, "prefs.js"), nil))
	must(write(filepath.Join(ffroot(), "profiles.ini"), []byte("[Profile0]\nName=Demo\nPath=demo\nIsRelative=1\n")))
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	must(e)
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	c := Config{Host: "ssh.example.com", User: "demo", SSHPort: 22, Port: port, Tunnels: 4, Expected: "203.0.113.42"}
	b, e := json.Marshal(c)
	must(e)
	must(write(configPath, b))
	must(setLanguage("en"))
	if os.Args[1] == "web" {
		go openSettings()
		openMonitor()
		return true
	}
	time.AfterFunc(30*time.Second, func() {
		fmt.Printf("native timeout: %+v\n", snapshot())
		disconnect()
		os.Exit(1)
	})
	return false
}
func recordPage(url string, monitorOnly bool) error {
	name := "settings"
	if monitorOnly {
		name = "monitor"
	}
	return write(filepath.Join(home, name+".url"), []byte(url))
}
func fixtureMetrics() metrics {
	mu.Lock()
	defer mu.Unlock()
	// A deterministic workload for screenshots. No real hosts or metrics.
	return metrics{Total: 4, Online: 3, Active: 6, Down: "3.50 MiB/s", Up: "96.00 KiB/s", Rows: []lane{
		{ID: 1, Online: true, State: currentLanguage().text("在线"), Active: 3, Down: "2.00 MiB/s", Up: "48.00 KiB/s", Delay: "72 ms", Load: 100},
		{ID: 2, Online: true, State: currentLanguage().text("在线"), Active: 2, Down: "1.00 MiB/s", Up: "32.00 KiB/s", Delay: "85 ms", Load: 50},
		{ID: 3, Online: true, State: currentLanguage().text("在线"), Active: 1, Down: "512.00 KiB/s", Up: "16.00 KiB/s", Delay: "99 ms", Load: 25},
		{ID: 4, State: currentLanguage().text("重连中"), Retries: 1, Down: "—", Up: "—", Delay: "—"},
	}}
}

var stage int

// Called on the native menu refresh path after labels have been applied.
func exercise(v View, check func(int, string, bool), invoke func(int)) {
	fmt.Printf("stage %d: %s online=%d ready=%t\n", stage, v.Status, v.Online, v.Ready)
	switch stage {
	case 0:
		check(start, "Start proxy", true)
		check(stop, "Stop proxy", false)
		fmt.Println("PASS native menu EN")
		stage++
		invoke(langChinese)
	case 1:
		if v.Language.Mode != "zh-CN" {
			return
		}
		check(start, "开启代理", true)
		check(stop, "关闭代理", false)
		fmt.Println("PASS native menu ZH")
		stage++
		invoke(start)
	case 2:
		if v.Online != 4 || !v.Ready || v.Color != 2 {
			return
		}
		check(stop, "关闭代理", true)
		check(start, "开启代理", false)
		fmt.Println("PASS start 4 local workers")
		stage++
		invoke(langEnglish)
	case 3:
		if v.Language.Mode != "en" {
			return
		}
		if v.Online != 4 {
			panic("language change lost workers")
		}
		check(stop, "Stop proxy", true)
		fmt.Println("PASS language while connected")
		stage++
		invoke(stop)
	case 4:
		if v.Active {
			return
		}
		check(start, "Start proxy", true)
		check(stop, "Stop proxy", false)
		fmt.Println("PASS stop and quit")
		stage++
		invoke(quit)
	}
}
