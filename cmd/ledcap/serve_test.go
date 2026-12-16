package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testHandler() http.Handler {
	s := &server{o: opts{color: "white"}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/status", s.status)
	mux.HandleFunc("POST /api/preview", s.preview)
	mux.HandleFunc("POST /api/send", s.send)
	return localOnly(mux)
}

func do(h http.Handler, method, target, host, origin, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Host = host
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestPreviewEndpoint(t *testing.T) {
	w := do(testHandler(), "POST", "/api/preview", "127.0.0.1:8737", "http://127.0.0.1:8737", `{"text":"A","color":"red"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"h":16`) || !strings.Contains(w.Body.String(), "1") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestSendNeedsConnection(t *testing.T) {
	w := do(testHandler(), "POST", "/api/send", "localhost:8737", "", `{"text":"A"}`)
	if w.Code != 400 || !strings.Contains(w.Body.String(), "not connected") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestBlocksForeignHostAndOrigin(t *testing.T) {
	h := testHandler()
	if w := do(h, "GET", "/api/status", "evil.example:8737", "", ""); w.Code != 403 {
		t.Fatalf("foreign host allowed: %d", w.Code)
	}
	if w := do(h, "POST", "/api/preview", "127.0.0.1:8737", "https://evil.example", `{"text":"A"}`); w.Code != 403 {
		t.Fatalf("foreign origin allowed: %d", w.Code)
	}
	if w := do(h, "GET", "/api/status", "[::1]:8737", "", ""); w.Code != 200 {
		t.Fatalf("ipv6 loopback refused: %d", w.Code)
	}
}

func TestSimpleFrames(t *testing.T) {
	if _, err := simpleFrame("bright", "300"); err == nil {
		t.Fatal("accepted 300")
	}
	f, err := simpleFrame("raw", "08 0x80")
	if err != nil || len(f) != 7 {
		t.Fatalf("% x %v", f, err)
	}
	if _, err := simpleFrame("mode", "sideways"); err == nil {
		t.Fatal("accepted bad mode")
	}
}
