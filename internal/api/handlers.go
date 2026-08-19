package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/LYH2263/go-schemareg"
	"github.com/LYH2263/go-schemareg/internal/compat"
)

func (s *Server) handleStats(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.reg.Stats())
}

func (s *Server) handleListSubjects(w http.ResponseWriter, _ *http.Request) {
	names, err := s.reg.ListSubjects()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subjects": names})
}

func (s *Server) handleListVersions(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	vers, err := s.reg.ListVersions(name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subject": name, "versions": vers})
}

func (s *Server) handleGetVersion(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	ver, err := strconv.Atoi(r.PathValue("ver"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad version"})
		return
	}
	raw, err := s.reg.GetSchema(name, ver)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"subject": name,
		"version": ver,
		"schema":  string(raw),
	})
}

type registerBody struct {
	Subject string `json:"subject"`
	Schema  string `json:"schema"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "read body"})
		return
	}
	var rb registerBody
	if err := json.Unmarshal(body, &rb); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json"})
		return
	}
	if rb.Subject == "" {
		rb.Subject = name
	}
	schema := []byte(rb.Schema)
	if len(schema) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "empty schema"})
		return
	}
	ver, err := s.reg.Register(rb.Subject, schema)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subject": rb.Subject, "version": ver})
}

type compatBody struct {
	Schema string `json:"schema"`
	Mode   string `json:"mode"`
}

func (s *Server) handleCompat(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "read body"})
		return
	}
	var cb compatBody
	if err := json.Unmarshal(body, &cb); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json"})
		return
	}
	mode := compat.ParseMode(cb.Mode)
	if mode == compat.ModeNone {
		mode = schemareg.CompatBackward
	}
	ok, err := s.reg.CheckCompat(name, []byte(cb.Schema), mode)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"compatible": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"compatible": ok})
}
