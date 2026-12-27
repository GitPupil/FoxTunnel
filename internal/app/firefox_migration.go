package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const legacyHeader = "// Managed by AliyunTray for Firefox"

func legacyName(want string) string {
	s := strings.Replace(want, "FoxTunnel for Firefox", "AliyunTray for Firefox", 1)
	return strings.Replace(s, "/FoxTunnel.pac\"", "/AliyunTray.pac\"", 1)
}

func legacyPrefs(path string) string {
	return legacyName(prefs(path, true))
}

func legacyManual(path string, port int) string {
	return legacyName(manual(path, port))
}

func samePAC(a, b []byte) bool {
	return bytes.Equal(bytes.ReplaceAll(a, []byte("\r\n"), []byte("\n")), bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
}

func readRegular(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("unexpected Firefox file type")
	}
	return os.ReadFile(path)
}

// A legacy profile is eligible only if all its files match the saved port.
// Never replace a different PAC or switch a manual profile to automatic.
func legacyPlan(p string, data []byte, oldPort, newPort int) ([]localEdit, error) {
	info, err := os.Lstat(p)
	if err != nil || !info.IsDir() {
		return nil, errors.New("invalid profile directory")
	}
	user := filepath.Join(p, "user.js")
	current, err := readRegular(user)
	if err != nil || !bytes.Equal(data, current) {
		return nil, errors.New("profile changed")
	}
	if string(data) == legacyManual(p, oldPort) {
		return []localEdit{{user, data, []byte(manual(p, newPort)), false}}, nil
	}
	if string(data) != legacyPrefs(p) {
		return nil, errors.New("custom legacy preferences")
	}
	old, err := readRegular(filepath.Join(p, "AliyunTray.pac"))
	if err != nil || !samePAC(old, []byte(pacData(oldPort))) {
		return nil, errors.New("unrecognized legacy PAC")
	}
	target := filepath.Join(p, "FoxTunnel.pac")
	existing, err := readRegular(target)
	missing := os.IsNotExist(err)
	if !missing && (err != nil || !samePAC(existing, old)) {
		return nil, errors.New("conflicting PAC")
	}
	var edits []localEdit
	if missing || oldPort != newPort {
		edits = append(edits, localEdit{target, existing, []byte(pacData(newPort)), missing})
	}
	return append(edits, localEdit{user, data, []byte(prefs(p, true)), false}), nil
}

func backupLegacy(edit localEdit) error {
	p := filepath.Dir(edit.path)
	root := filepath.Join(dir, "Backups")
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	dst, err := os.MkdirTemp(root, "Firefox-")
	if err != nil {
		return err
	}
	for _, name := range []string{"user.js", "AliyunTray.pac", "FoxTunnel.pac"} {
		if name != "user.js" && string(edit.old) != legacyPrefs(p) {
			break
		}
		data, err := readRegular(filepath.Join(p, name))
		if name == "FoxTunnel.pac" && os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if name == "user.js" && !bytes.Equal(data, edit.old) {
			return errors.New("profile changed")
		}
		if err = os.WriteFile(filepath.Join(dst, name), data, 0600); err != nil {
			return err
		}
	}
	return nil
}

// Run once after taking the instance lock. Skip unrelated profiles and leave
// conflicts for the settings diagnostic; a failed backup prevents all writes.
func migrateLegacyFirefox(ps []Profile, port int) {
	if port < 1024 || port > 65535 || port == 47183 {
		return
	}
	for _, p := range ps {
		data, err := readRegular(filepath.Join(p.Path, "user.js"))
		if err != nil || !bytes.HasPrefix(data, []byte(legacyHeader)) {
			continue
		}
		edits, err := legacyPlan(p.Path, data, port, port)
		if err == nil {
			_ = applyEdits(edits)
		}
	}
}
