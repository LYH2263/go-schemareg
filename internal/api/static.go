package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && !strings.HasPrefix(r.URL.Path, "/static") {
		// 让 mux 其它路由优先；此处兜底
	}
	dir := lookupWeb(s.opts.WebDir)
	if s.opts.WebFS != nil {
		http.FileServer(http.FS(s.opts.WebFS)).ServeHTTP(w, r)
		return
	}
	path := filepath.Join(dir, "index.html")
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		cand := filepath.Join(dir, strings.TrimPrefix(r.URL.Path, "/"))
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			http.ServeFile(w, r, cand)
			return
		}
	}
	http.ServeFile(w, r, path)
}
