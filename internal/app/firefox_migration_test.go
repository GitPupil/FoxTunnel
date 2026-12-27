package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyMigration(t *testing.T) {
	saved := dir
	defer func() { dir = saved }()
	for _, tc := range []string{"automatic", "manual", "custom PAC", "custom prefs", "existing target", "backup failure", "wrong port", "missing PAC", "same target"} {
		t.Run(tc, func(t *testing.T) {
			dir = t.TempDir()
			p := filepath.Join(t.TempDir(), "FoxTunnel demo")
			if err := os.Mkdir(p, 0700); err != nil {
				t.Fatal(err)
			}
			put := func(n, s string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(p, n), []byte(s), 0600); err != nil {
					t.Fatal(err)
				}
			}
			read := func(n string) string {
				t.Helper()
				b, e := os.ReadFile(filepath.Join(p, n))
				if e != nil {
					t.Fatal(e)
				}
				return string(b)
			}
			user := legacyPrefs(p)
			old := strings.ReplaceAll(strings.ReplaceAll(pacData(1080), "\r", ""), "\n", "\r\n")
			switch tc {
			case "manual":
				user = legacyManual(p, 1080)
			case "custom PAC":
				old += "// custom"
			case "custom prefs":
				user += "// custom"
			case "wrong port":
				old = pacData(1088)
			case "existing target":
				put("FoxTunnel.pac", "other")
			case "same target":
				put("FoxTunnel.pac", old)
			case "backup failure":
				if err := os.WriteFile(filepath.Join(dir, "Backups"), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			put("user.js", user)
			if tc != "manual" && tc != "missing PAC" {
				put("AliyunTray.pac", old)
			}
			ps := []Profile{{Path: p, Managed: true}}
			success := tc == "automatic" || tc == "manual" || tc == "same target"
			edits, managed, err := planBrowser(ps, 1080, 1080)
			if success && (err != nil || !managed || len(edits) == 0) {
				t.Fatalf("legacy misclassified: %v", err)
			}
			if !success && tc != "backup failure" && err == nil {
				t.Fatal("missed custom file")
			}
			migrateLegacyFirefox(ps, 1080)
			migrateLegacyFirefox(ps, 1080)
			if !success {
				if read("user.js") != user {
					t.Fatal("changed profile")
				}
				if tc == "existing target" {
					if read("FoxTunnel.pac") != "other" {
						t.Fatal("overwritten")
					}
				} else if _, e := os.Stat(filepath.Join(p, "FoxTunnel.pac")); !os.IsNotExist(e) {
					t.Fatal("unexpected PAC")
				}
				return
			}
			want := prefs(p, true)
			if tc == "manual" {
				want = manual(p, 1080)
			} else if read("AliyunTray.pac") != old || !samePAC([]byte(read("FoxTunnel.pac")), []byte(old)) {
				t.Fatal("routing changed")
			}
			if read("user.js") != want {
				t.Fatal("wrong migrated preferences")
			}
			backups, err := os.ReadDir(filepath.Join(dir, "Backups"))
			if err != nil || len(backups) != 1 {
				t.Fatal("expected one backup")
			}
			b := filepath.Join(dir, "Backups", backups[0].Name())
			for name, expected := range map[string]string{"user.js": user, "AliyunTray.pac": old} {
				if name != "user.js" && tc == "manual" {
					continue
				}
				data, e := os.ReadFile(filepath.Join(b, name))
				if e != nil || string(data) != expected {
					t.Fatal("missing backup", name)
				}
			}
			edits, managed, err = planBrowser(ps, 1080, 1080)
			if err != nil || !managed || len(edits) != 0 {
				t.Fatal("false warning after migration")
			}
		})
	}
}
