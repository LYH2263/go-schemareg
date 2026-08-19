package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/LYH2263/go-schemareg"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	code := http.StatusBadRequest
	switch {
	case errors.Is(err, schemareg.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, schemareg.ErrClosed), errors.Is(err, schemareg.ErrNilStore):
		code = http.StatusServiceUnavailable
	case errors.Is(err, schemareg.ErrIncompatible):
		code = http.StatusConflict
	case errors.Is(err, schemareg.ErrPersist):
		code = http.StatusInternalServerError
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}
