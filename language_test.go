package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

func isolatedLanguage(t *testing.T) {
	t.Helper()
	oldPath, old := languagePath, currentLanguage()
	languagePath = filepath.Join(t.TempDir(), "language.txt")
	t.Cleanup(func() {
		languageMu.Lock()
		defer languageMu.Unlock()
		languagePath, language = oldPath, old
	})
}

func TestLanguageDetection(t *testing.T) {
	for input, want := range map[string]string{"zh_CN": "zh-CN", "ZH-Hant-TW": "zh-CN", "en-US": "en", "fr": "en", "": "en"} {
		if l := resolveLanguage("auto", input); l.Code != want {
			t.Fatal(input, l)
		}
	}
	if firstAppleLanguage("(\n    \"zh-Hans-CN\",\n    \"en-US\"\n)") != "zh-Hans-CN" || firstAppleLanguage("(\n en\n)") != "en" {
		t.Fatal("macOS language list")
	}
	isolatedLanguage(t)
	loadLanguage()
	t.Log("Native system language:", systemLanguage(), "initial:", currentLanguage())
	if currentLanguage() != resolveLanguage("auto", systemLanguage()) {
		t.Fatal("initial detection")
	}
	for _, i := range []int{langEnglish, langChinese, langAuto} {
		action(i)
		saved := currentLanguage()
		if saved.Mode != languageModes[i-langAuto] {
			t.Fatal(saved)
		}
		loadLanguage()
		if currentLanguage() != saved {
			t.Fatal("preference not restored")
		}
		v := snapshot()
		if title, on := v.label(i); on || !strings.HasPrefix(title, "✓") {
			t.Fatal(title)
		}
		if i == langEnglish {
			for j := range titles {
				title, _ := v.label(j)
				if j != langChinese && strings.ContainsFunc(title, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
					t.Fatal(title)
				}
			}
		}
	}
	if err := os.WriteFile(languagePath, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	loadLanguage()
	if currentLanguage().Mode != "auto" {
		t.Fatal("invalid preference")
	}
}

func TestLanguageEndpoint(t *testing.T) {
	isolatedLanguage(t)
	const origin = "http://127.0.0.1:13579"
	for _, tc := range []struct {
		origin, mode string
		code         int
	}{{origin, "en", 200}, {"https://example.org", "zh-CN", 403}, {origin, "invalid", 400}} {
		r := httptest.NewRequest("POST", origin+"/token/language", strings.NewReader("language="+tc.mode))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		serveLanguage(w, r, origin)
		if w.Code != tc.code || currentLanguage().Code != "en" {
			t.Fatal(w.Code, currentLanguage())
		}
	}
	if english("未保存 · 请检查 SSH 端口") != "Not saved · Check the SSH port." || english("SSH 已断开。Network failure") != "SSH disconnected. Network failure" {
		t.Fatal("messages")
	}
	if err := setLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	if name, _ := snapshot().label(start); name != "开启代理" {
		t.Fatal(name)
	}
}
