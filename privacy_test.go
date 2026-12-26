package main

import (
	"context"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivacyModes(t *testing.T) {
	oldDir, oldPrivacy, oldPool, oldView := dir, privacy, current, view
	defer func() { dir, privacy, current, view = oldDir, oldPrivacy, oldPool, oldView }()
	dir = t.TempDir()
	privacy = readPrivacy()
	if privacy.valid() || privacy.allowed() {
		t.Fatal("unexpected permission")
	}
	p := &pool{ctx: context.Background(), workers: []*worker{{ready: true}}}
	current = p
	calls := 0
	lookup := func(context.Context, Config) (string, string) { calls++; return "192.0.2.1", "" }
	runProbe(p, true, lookup)
	runProbe(p, false, lookup)
	if calls != 0 || !view.Ready || view.IP != "—" {
		t.Fatal(view)
	}
	for _, item := range []int{refresh, browser} {
		if _, enabled := snapshot().label(item); enabled {
			t.Fatal("IP action enabled")
		}
	}
	const origin = "http://127.0.0.1:8080"
	save := func(mode, revision, source string, want int) {
		body := url.Values{"mode": {mode}, "revision": {revision}}
		r := httptest.NewRequest("POST", origin+"/privacy", strings.NewReader(body.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", source)
		w := httptest.NewRecorder()
		servePrivacy(w, r, origin)
		if w.Code != want {
			t.Fatalf("save %s got %d want %d", mode, w.Code, want)
		}
	}
	save("auto", "", "https://example.org", 403)
	save("invalid", "", origin, 400)
	save("manual", "", origin, 200)
	save("auto", "", origin, 409)
	runProbe(p, true, lookup)
	if calls != 0 {
		t.Fatal("manual triggered automatically")
	}
	runProbe(p, false, lookup)
	if calls != 1 {
		t.Fatal(calls)
	}
	save("auto", privacy.Revision, origin, 200)
	if readPrivacy() != privacy {
		t.Fatal("persistence")
	}
	runProbe(p, true, lookup)
	if calls != 2 {
		t.Fatal(calls)
	}
	runProbe(p, true, func(ctx context.Context, _ Config) (string, string) {
		save("off", privacy.Revision, origin, 200)
		if ctx.Err() == nil {
			t.Fatal("not canceled")
		}
		return "192.0.2.2", ""
	})
	if view.IP != "—" || privacy.allowed() {
		t.Fatal("stale IP")
	}
	for _, bad := range []string{"{", `{"Version":"old","Mode":"auto","Revision":"1"}`} {
		if err := os.WriteFile(privacyPath(), []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if readPrivacy().valid() {
			t.Fatal("invalid preferences accepted")
		}
	}
}

func TestStrictProfile(t *testing.T) {
	path := t.TempDir()
	for _, mode := range []string{"strict", "auto", "strict", "manual", "strict"} {
		if err := applyFirefox(path, 1080, mode); err != nil {
			t.Fatal(err)
		}
	}
	edits, managed, err := planBrowser([]Profile{{Path: path}}, 1080, 1081)
	if err != nil || !managed || len(edits) != 1 || strictPort(string(edits[0].next)) != 1081 {
		t.Fatal("unsafe port repair", err)
	}
	custom := strictPrefs(1080) + "// custom"
	if err := os.WriteFile(filepath.Join(path, "user.js"), []byte(custom), 0600); err != nil {
		t.Fatal(err)
	}
	if applyFirefox(path, 1081, "auto") == nil {
		t.Fatal("overwrote custom preferences")
	}
}
