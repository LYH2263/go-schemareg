// Package api 提供 schemad HTTP 管理接口。
package api

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/LYH2263/go-schemareg"
)

// Options HTTP 服务选项。
type Options struct {
	WebDir    string
	WebFS     fs.FS
	AllowCORS bool
}

// Server HTTP 门面。
type Server struct {
	reg  *schemareg.Registry
	mux  *http.ServeMux
	opts Options
}

// New 构造 API Server。
func New(reg *schemareg.Registry, opts Options) *Server {
	s := &Server{reg: reg, mux: http.NewServeMux(), opts: opts}
	s.routes()
	return s
}

// Handler 返回 http.Handler。
func (s *Server) Handler() http.Handler { return s }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.opts.AllowCORS {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ts": time.Now().UTC()})
}

func lookupWeb(dir string) string {
	if dir == "" {
		dir = "web"
	}
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		return dir
	}
	exe, err := os.Executable()
	if err == nil {
		cand := filepath.Join(filepath.Dir(exe), "web")
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			return cand
		}
	}
	return dir
}
