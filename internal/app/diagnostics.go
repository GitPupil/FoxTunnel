package app

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	assets "foxtunnel"
)

type healthReport struct {
	Revision                                   string
	Missing                                    []string
	Profiles                                   int
	Port, Suggest                              int
	Active, Managed, NeedsPAC, Conflict, Saved bool
	Outcome                                    string
}

func componentPresent(path string) bool {
	f, e := os.Stat(path)
	return e == nil && f.Mode().IsRegular() && (runtime.GOOS == "windows" || f.Mode().Perm()&0111 != 0)
}
func firefoxInstalled() bool {
	if runtime.GOOS == "darwin" {
		for _, base := range []string{"/Applications", filepath.Join(home, "Applications")} {
			if componentPresent(filepath.Join(base, "Firefox.app", "Contents", "MacOS", "firefox")) {
				return true
			}
		}
	} else {
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
			if b := os.Getenv(env); b != "" && componentPresent(filepath.Join(b, "Mozilla Firefox", "firefox.exe")) {
				return true
			}
		}
	}
	return false
}

func freePort(preferred int) int {
	if preferred < 1024 || preferred > 65535 || preferred == 47183 {
		preferred = 0
	}
	for i := 0; i < 4; i++ {
		l, err := net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(preferred))
		preferred = 0
		if err != nil {
			continue
		}
		n := l.Addr().(*net.TCPAddr).Port
		l.Close()
		if n >= 1024 && n != 47183 {
			return n
		}
	}
	return 0
}

func pacData(port int) string {
	return strings.Replace(assets.PAC, ":1080;", fmt.Sprintf(":%d;", port), 1)
}

func ownedPAC(data []byte) bool {
	text := strings.ReplaceAll(string(data), "\r", "")
	_, suffix, ok := strings.Cut(text, "127.0.0.1:")
	if !ok {
		return false
	}
	port, _, ok := strings.Cut(suffix, ";")
	n, e := strconv.Atoi(port)
	return ok && e == nil && strings.ReplaceAll(pacData(n), "\r", "") == text
}

// Only consider profiles with a complete, matching managed user.js.
// Preflight every target before modifying any of them.
type localEdit struct {
	path      string
	old, next []byte
	missing   bool
}

func planBrowser(ps []Profile, oldPort, newPort int) ([]localEdit, bool, error) {
	var edits []localEdit
	managed := false
	for _, p := range ps {
		path := filepath.Join(p.Path, "user.js")
		data, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return nil, false, err
		}
		if strings.HasPrefix(string(data), legacyHeader) {
			legacy, e := legacyPlan(p.Path, data, oldPort, newPort)
			if e != nil {
				return nil, false, e
			}
			managed = true
			edits = append(edits, legacy...)
			continue
		}
		if n := strictPort(string(data)); n != 0 {
			managed = true
			if n != newPort {
				edits = append(edits, localEdit{path, data, []byte(strictPrefs(newPort)), false})
			}
			continue
		}
		if matchesPrefs(string(data), manual(p.Path, oldPort)) {
			managed = true
			if oldPort != newPort {
				edits = append(edits, localEdit{path, data, []byte(manual(p.Path, newPort)), false})
			}
			continue
		}
		if string(data) != prefs(p.Path, true) {
			if p.Managed || strings.HasPrefix(string(data), "// Managed by FoxTunnel") {
				return nil, false, errors.New("profile changed")
			}
			continue
		}
		managed = true
		path = filepath.Join(p.Path, "FoxTunnel.pac")
		old, e := os.ReadFile(path)
		if e != nil && !os.IsNotExist(e) {
			return nil, false, e
		}
		if e == nil && !ownedPAC(old) {
			return nil, false, errors.New("custom PAC")
		}
		if !samePAC(old, []byte(pacData(newPort))) {
			edits = append(edits, localEdit{path, old, []byte(pacData(newPort)), os.IsNotExist(e)})
		}
	}
	return edits, managed, nil
}

func applyEdits(edits []localEdit) (err error) {
	for _, edit := range edits {
		if filepath.Base(edit.path) == "user.js" && strings.HasPrefix(string(edit.old), legacyHeader) {
			if err := backupLegacy(edit); err != nil {
				return err
			}
		}
	}
	applied := 0
	defer func() {
		if err == nil {
			return
		}
		for i := applied - 1; i >= 0; i-- {
			e := edits[i]
			current, readErr := os.ReadFile(e.path)
			if readErr != nil || string(current) != string(e.next) {
				continue
			}
			if e.missing {
				err = errors.Join(err, os.Remove(e.path))
			} else {
				err = errors.Join(err, write(e.path, e.old))
			}
		}
	}()
	for _, edit := range edits {
		f, e := os.Lstat(edit.path)
		if edit.missing {
			if !os.IsNotExist(e) {
				return errors.New("file appeared")
			}
		} else {
			if e != nil || !f.Mode().IsRegular() {
				return errors.New("not a regular file")
			}
			old, e := os.ReadFile(edit.path)
			if e != nil || string(old) != string(edit.old) {
				return errors.New("file changed")
			}
		}
		if err = write(edit.path, edit.next); err != nil {
			return err
		}
		applied++
	}
	return nil
}

func diagnose(port int, repair bool, revision string) healthReport {
	h := healthReport{Missing: []string{}}
	for _, name := range []string{"ssh", "ssh-keyscan", "curl"} {
		if !componentPresent(tool(name)) {
			h.Missing = append(h.Missing, name)
		}
	}
	if runtime.GOOS == "windows" {
		if !componentPresent(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")) {
			h.Missing = append(h.Missing, "Windows PowerShell")
		}
	} else if !componentPresent(tool("osascript")) {
		h.Missing = append(h.Missing, "osascript")
	}
	if !firefoxInstalled() {
		h.Missing = append(h.Missing, "Firefox")
	}
	ps := profiles(ffroot())
	h.Profiles = len(ps)
	if !actions.TryLock() {
		h.Outcome = "busy"
		return h
	}
	defer actions.Unlock()
	mu.Lock()
	defer mu.Unlock()
	book, err := loadBook()
	c := book.Config
	h.Saved = err == nil && c.Host != ""
	if repair && revision != book.Revision {
		h.Outcome = "stale"
		return h
	}
	if h.Saved {
		port = c.Port
	}
	h.Port = port
	h.Active = current != nil
	h.Suggest = port
	if !h.Active {
		h.Suggest = freePort(port)
	}
	if !h.Saved || h.Suggest == 0 {
		return h
	}
	edits, managed, err := planBrowser(ps, port, h.Suggest)
	h.Managed = managed
	h.NeedsPAC = len(edits) > 0
	h.Conflict = err != nil
	if !repair || h.Active || h.Conflict {
		return h
	}
	if h.Suggest != port {
		data, e := os.ReadFile(configPath)
		if e != nil && !os.IsNotExist(e) {
			h.Outcome = "error"
			return h
		}
		c.Port = h.Suggest
		book.Config = c
		next, _ := book.encode()
		h.Revision = book.Revision
		edits = append(edits, localEdit{configPath, data, next, os.IsNotExist(e)})
	}
	if len(edits) == 0 {
		return h
	}
	if applyEdits(edits) != nil {
		h.Outcome = "error"
		return h
	}
	view.Addr = c.addr()
	h.Port = h.Suggest
	h.NeedsPAC = false
	h.Outcome = "fixed"
	return h
}
