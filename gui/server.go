package gui

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"
)

//go:embed web
var webFS embed.FS

// Server is the local HTTP control panel: a tiny JSON API plus the embedded
// single-page UI, meant to be opened in the user's normal browser (desktop)
// or an in-app WebView (mobile/future).
type Server struct {
	mgr *Manager
}

func NewServer(mgr *Manager) *Server {
	return &Server{mgr: mgr}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatalf("gui: embedded web assets missing: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))

	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/register", s.handleRegister)
	mux.HandleFunc("/api/connect", s.handleConnect)
	mux.HandleFunc("/api/disconnect", s.handleDisconnect)
	mux.HandleFunc("/api/logs", s.handleLogs)

	return mux
}

// ListenAndOpen starts the server on 127.0.0.1:<port> (0 = random free port)
// and returns the URL it is listening on, without blocking.
func (s *Server) ListenAndOpen(port int) (string, error) {
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return "", err
	}
	url := "http://" + ln.Addr().String() + "/"
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("gui: server stopped: %v", err)
		}
	}()
	return url, nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.mgr.Status())
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		DeviceName string `json:"device_name"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	out, err := s.mgr.Register(body.DeviceName)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error(), "output": out})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "output": out})
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Mode      string `json:"mode"`
		Bind      string `json:"bind"`
		Port      string `json:"port"`
		Bypass    bool   `json:"bypass"`
		BypassSNI string `json:"bypass_sni"`
		HTTP2     bool   `json:"http2"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if body.Mode == "" {
		body.Mode = string(ModeSocks)
	}
	err := s.mgr.Connect(ConnectOptions{
		Mode:      Mode(body.Mode),
		Bind:      body.Bind,
		Port:      body.Port,
		Bypass:    body.Bypass,
		BypassSNI: body.BypassSNI,
		HTTP2:     body.HTTP2,
	})
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.Disconnect(); err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.mgr.Logs())
}
