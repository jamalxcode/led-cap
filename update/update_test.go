package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"1.2.0", "1.1.0", true}, {"v1.2", "1.1.9", true}, {"1.10.0", "1.9.3", true},
		{"1.1.0", "1.1.0", false}, {"1.0.9", "1.1", false}, {"2.0.0", "dev", false}, {"junk", "1.0.0", false},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

// fakeApp makes a signed bundle whose executable prints marker.
func fakeApp(t *testing.T, dir, id, marker string) string {
	t.Helper()
	app := filepath.Join(dir, AppName)
	os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0o755)
	os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict><key>CFBundleIdentifier</key><string>`+id+`</string>
<key>CFBundleExecutable</key><string>ledcap</string></dict></plist>`), 0o644)
	os.WriteFile(filepath.Join(app, "Contents", "MacOS", "ledcap"), []byte("#!/bin/sh\necho "+marker+"\n"), 0o755)
	if out, err := exec.Command("codesign", "--force", "--deep", "--sign", "-", app).CombinedOutput(); err != nil {
		t.Fatalf("codesign: %v %s", err, out)
	}
	return app
}

func zipOf(t *testing.T, app string) []byte {
	t.Helper()
	z := filepath.Join(t.TempDir(), "a.zip")
	if out, err := exec.Command("ditto", "-c", "-k", "--keepParent", app, z).CombinedOutput(); err != nil {
		t.Fatalf("ditto: %v %s", err, out)
	}
	b, _ := os.ReadFile(z)
	return b
}

func server(t *testing.T, zip []byte, sum string) *Checker {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	prefix := srv.URL + "/dl/"
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v9.0.0","body":"new stuff","assets":[
		 {"name":"LEDCap.apk","browser_download_url":"%[1]sLEDCap.apk"},
		 {"name":"LEDCap-mac.zip","browser_download_url":"https://evil.example/LEDCap-mac.zip"},
		 {"name":"LEDCap-mac.zip","browser_download_url":"%[1]sLEDCap-mac.zip"},
		 {"name":"LEDCap-mac.zip.sha256","browser_download_url":"%[1]sLEDCap-mac.zip.sha256"}]}`, prefix)
	})
	mux.HandleFunc("/dl/LEDCap-mac.zip", func(w http.ResponseWriter, r *http.Request) { w.Write(zip) })
	mux.HandleFunc("/dl/LEDCap-mac.zip.sha256", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  LEDCap-mac.zip\n", sum)
	})
	return &Checker{Client: srv.Client(), LatestURL: srv.URL + "/latest", Prefix: prefix}
}

func run(t *testing.T, app string) string {
	out, err := exec.Command(filepath.Join(app, "Contents", "MacOS", "ledcap")).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestUpdateEndToEnd(t *testing.T) {
	installed := fakeApp(t, t.TempDir(), BundleID, "old")
	zip := zipOf(t, fakeApp(t, t.TempDir(), BundleID, "new"))
	h := sha256.Sum256(zip)
	c := server(t, zip, hex.EncodeToString(h[:]))

	rel, err := c.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rel.Version != "9.0.0" || !strings.HasPrefix(rel.ZipURL, c.Prefix) || rel.SumURL == "" {
		t.Fatalf("release %+v", rel)
	}
	p, err := c.Download(context.Background(), rel, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if u, err := Install(p, installed); err != nil {
		t.Fatalf("install: %v (unpacked %q)", err, u)
	}
	if got := run(t, installed); got != "new" {
		t.Fatalf("installed app prints %q", got)
	}
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(installed), ".ledcap-update-*"))
	if len(left) != 0 {
		t.Fatalf("leftovers %v", left)
	}
}

func TestBadChecksumRefused(t *testing.T) {
	zip := zipOf(t, fakeApp(t, t.TempDir(), BundleID, "new"))
	c := server(t, zip, strings.Repeat("0", 64))
	rel, err := c.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Download(context.Background(), rel, t.TempDir()); err == nil {
		t.Fatal("a mismatched download was accepted")
	}
}

func TestWrongAppRefused(t *testing.T) {
	installed := fakeApp(t, t.TempDir(), BundleID, "old")
	zipPath := filepath.Join(t.TempDir(), ZipName)
	os.WriteFile(zipPath, zipOf(t, fakeApp(t, t.TempDir(), "com.someone.else", "evil")), 0o644)
	if _, err := Install(zipPath, installed); err == nil {
		t.Fatal("installed another app")
	}
	if got := run(t, installed); got != "old" {
		t.Fatalf("the old app was damaged: %q", got)
	}
}
