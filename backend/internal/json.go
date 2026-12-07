package internal

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// ErrorResponse ist das einheitliche Fehlerformat: {"error": "..."}
type ErrorResponse struct {
	Error string `json:"error" example:"nicht gefunden"`
}

// 📤 Antwort als JSON schreiben
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}

// 📤 Fehler einheitlich als {"error": "..."} (Folie 3)
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

// 📥 JSON aus dem Body in ein struct lesen
func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

// 🚦 DB-Fehler → 404 oder 500
func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "nicht gefunden")
		return
	}
	log.Printf("store: %v", err)
	writeError(w, http.StatusInternalServerError, "interner Fehler")
}
