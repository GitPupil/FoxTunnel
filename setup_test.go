package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHostOffer(t *testing.T) {
	key := []byte("example public host key")
	hash := sha256.Sum256(key)
	fp := "SHA256:" + base64.RawStdEncoding.EncodeToString(hash[:])
	target := "[example.test]:2222"
	log := "debug1: Server host key: ssh-ed25519 " + fp + "\r\nNo ED25519 host key is known for " + target + " and you have requested strict checking.\r\nHost key verification failed."
	line := target + " ssh-ed25519 " + base64.StdEncoding.EncodeToString(key)
	if got, digest := verifiedRecord(log, line); got != line || digest != fp {
		t.Fatal(got, digest)
	}
	for _, bad := range []string{log + " REVOKED", log + " REMOTE HOST IDENTIFICATION HAS CHANGED", log + " Executing proxy command", strings.Replace(log, "2222", "77777", 1), strings.Replace(log, "example.test", "-option", 1)} {
		if got, _ := verifiedRecord(bad, line); got != "" {
			t.Fatal("unexpected host offer")
		}
	}
	if got, _ := verifiedRecord(log, line+"AAAA"); got != "" {
		t.Fatal("key did not match fingerprint")
	}
	path := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := appendKnownHost(path, line); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "original\n"+line+"\n" {
		t.Fatal("lost existing keys")
	}
}

func TestConfirmationBoundToSession(t *testing.T) {
	for _, offer := range []hostOffer{
		{config: Config{Host: "other.test"}, token: "same", expires: time.Now().Add(time.Minute)},
		{config: Config{}, token: "same", expires: time.Now().Add(-time.Minute)},
		{config: Config{}, token: "different", expires: time.Now().Add(time.Minute)},
	} {
		s := setupSession{pending: offer}
		if s.check(context.Background(), Config{}, "same").Status != "expired" || s.pending.token != "" {
			t.Fatal("stale confirmation")
		}
	}
}

func TestSetupRequestBoundary(t *testing.T) {
	for _, action := range []string{"browse", "check", "diagnose", "repair", "port"} {
		for _, test := range []struct {
			method, origin string
			code           int
		}{{"GET", "http://localhost", 403}, {"POST", "https://other.test", 403}, {"POST", "", 403}, {"POST", "http://localhost", 400}} {
			r := httptest.NewRequest(test.method, "/"+action, strings.NewReader("key="+strings.Repeat("x", 9000)))
			r.Header.Set("Origin", test.origin)
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			new(setupSession).serve(w, r, "http://localhost", action)
			if w.Code != test.code {
				t.Fatal(action, w.Code)
			}
		}
	}
}
