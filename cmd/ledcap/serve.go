package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jamalxcode/led-cap/ble"
	"github.com/jamalxcode/led-cap/protocol"
)

//go:embed ui.html
var uiHTML []byte

type server struct {
	o  opts
	mu sync.Mutex
	c  *ble.Cap
}

type req struct {
	Text  string `json:"text"`
	Color string `json:"color"`
	Mode  string `json:"mode"`
	Thin  bool   `json:"thin"`
	Cmd   string `json:"cmd"`
	Arg   string `json:"arg"`
	H     int    `json:"height"`
	W     int    `json:"width"`
}

func serve(o opts) error {
	host, _, err := net.SplitHostPort(o.addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("refusing to listen on %s: the UI only binds to this computer (127.0.0.1)", o.addr)
	}
	s := &server{o: o}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
		w.Write(uiHTML)
	})
	mux.HandleFunc("GET /api/status", s.status)
	mux.HandleFunc("POST /api/connect", s.connect)
	mux.HandleFunc("POST /api/disconnect", s.disconnect)
	mux.HandleFunc("POST /api/preview", s.preview)
	mux.HandleFunc("POST /api/send", s.send)
	mux.HandleFunc("POST /api/cmd", s.cmd)
	fmt.Printf("ledcap UI: http://%s  (Ctrl-C to quit)\n", o.addr)
	srv := &http.Server{Addr: o.addr, Handler: localOnly(mux), ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}

// localOnly blocks requests whose Host or Origin isn't this machine
// (stops other websites from driving the cap through your browser).
func localOnly(h http.Handler) http.Handler {
	ok := func(hostport string) bool {
		host := hostport
		if hh, _, err := net.SplitHostPort(hostport); err == nil {
			host = hh
		}
		host = strings.Trim(host, "[]")
		return host == "localhost" || host == "127.0.0.1" || host == "::1"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ok(r.Host) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" {
			o = strings.TrimPrefix(strings.TrimPrefix(o, "http://"), "https://")
			if !ok(o) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		h.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(v)
}

func decode(r *http.Request) (req, error) {
	var q req
	err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<16)).Decode(&q)
	return q, err
}

func (s *server) statusMap() map[string]any {
	h, w := panelSize(s.o, s.c)
	m := map[string]any{"connected": s.c != nil, "height": h, "width": w}
	if s.c != nil {
		m["name"] = s.c.Name
	}
	return m
}

func (s *server) status(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reply(w, s.statusMap(), nil)
}

func (s *server) connect(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c == nil {
		c, err := ble.Connect(s.o.name, 10*time.Second)
		if err != nil {
			reply(w, nil, err)
			return
		}
		c.Verbose = s.o.verbose
		s.c = c
		log.Printf("connected to %s", c.Name)
	}
	reply(w, s.statusMap(), nil)
}

func (s *server) disconnect(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c != nil {
		s.c.Close()
		s.c = nil
	}
	reply(w, s.statusMap(), nil)
}

func (s *server) grid(q req) (*protocol.Grid, error) {
	h, wd := panelSize(s.o, s.c)
	if q.H > 0 {
		h = q.H
	}
	if q.W > 0 {
		wd = q.W
	}
	o := s.o
	o.color, o.thin = q.Color, q.Thin
	if o.color == "" {
		o.color = "white"
	}
	return renderText(q.Text, o, h, wd)
}

func (s *server) preview(w http.ResponseWriter, r *http.Request) {
	q, err := decode(r)
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	g, err := s.grid(q)
	s.mu.Unlock()
	if err != nil {
		reply(w, nil, err)
		return
	}
	// one char per pixel: 0-7 = bits B G R
	var sb strings.Builder
	for _, p := range g.Px {
		v := 0
		if p[0] {
			v |= 1
		}
		if p[1] {
			v |= 2
		}
		if p[2] {
			v |= 4
		}
		sb.WriteByte(byte('0' + v))
	}
	reply(w, map[string]any{"w": g.W, "h": g.H, "px": sb.String()}, nil)
}

func (s *server) send(w http.ResponseWriter, r *http.Request) {
	q, err := decode(r)
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c == nil {
		reply(w, nil, fmt.Errorf("not connected"))
		return
	}
	if strings.TrimSpace(q.Text) == "" {
		reply(w, nil, fmt.Errorf("type some text"))
		return
	}
	g, err := s.grid(q)
	if err != nil {
		reply(w, nil, err)
		return
	}
	mode, ok := protocol.Modes[q.Mode]
	if !ok {
		mode = protocol.ModeLeft
	}
	err = s.c.SendText(len([]rune(q.Text)), g, mode, nil)
	reply(w, map[string]bool{"ok": err == nil}, err)
}

func (s *server) cmd(w http.ResponseWriter, r *http.Request) {
	q, err := decode(r)
	if err != nil {
		reply(w, nil, err)
		return
	}
	if q.Cmd == "send" {
		reply(w, nil, fmt.Errorf("use /api/send"))
		return
	}
	frame, err := simpleFrame(q.Cmd, q.Arg)
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.c == nil {
		reply(w, nil, fmt.Errorf("not connected"))
		return
	}
	err = s.c.Write(frame, false)
	reply(w, map[string]bool{"ok": err == nil}, err)
}
