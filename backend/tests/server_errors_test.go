package tests

import (
	"errors"
	"net/http"
	"testing"
)

// errDB simuliert einen beliebigen Datenbankfehler.
var errDB = errors.New("db kaputt")

// Alle Fehlerzweige der Spalten-Handler in einer Tabelle.
func TestColumnErrors(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		failOn     map[string]error
		wantStatus int
	}{
		// GET /api/v2/column/{boardId}
		{"GET: ungültige boardId", http.MethodGet, "/api/v2/column/abc", "",
			nil, http.StatusBadRequest},
		{"GET: GetColumnsByBoardID schlägt fehl", http.MethodGet, "/api/v2/column/1", "",
			map[string]error{"GetColumnsByBoardID": errDB}, http.StatusInternalServerError},

		// POST /api/v2/column/
		{"POST: kaputtes JSON", http.MethodPost, "/api/v2/column/", `{"board_id": `,
			nil, http.StatusBadRequest},
		{"POST: name fehlt", http.MethodPost, "/api/v2/column/", `{"board_id": 1, "name": "   "}`,
			nil, http.StatusBadRequest},
		{"POST: board_id fehlt", http.MethodPost, "/api/v2/column/", `{"name": "Ideen"}`,
			nil, http.StatusBadRequest},
		{"POST: CreateColumn schlägt fehl", http.MethodPost, "/api/v2/column/", `{"board_id": 1, "name": "Ideen"}`,
			map[string]error{"CreateColumn": errDB}, http.StatusInternalServerError},

		// PUT /api/v2/column/
		{"PUT: kaputtes JSON", http.MethodPut, "/api/v2/column/", `nicht json`,
			nil, http.StatusBadRequest},
		{"PUT: id fehlt", http.MethodPut, "/api/v2/column/", `{"name": "Fertig"}`,
			nil, http.StatusBadRequest},
		{"PUT: name fehlt", http.MethodPut, "/api/v2/column/", `{"id": 1, "name": ""}`,
			nil, http.StatusBadRequest},
		{"PUT: unbekannte Spalte", http.MethodPut, "/api/v2/column/", `{"id": 99, "name": "Fertig"}`,
			nil, http.StatusNotFound},
		{"PUT: UpdateColumn schlägt fehl", http.MethodPut, "/api/v2/column/", `{"id": 1, "name": "Fertig"}`,
			map[string]error{"UpdateColumn": errDB}, http.StatusInternalServerError},
		{"PUT: GetColumnByID schlägt fehl", http.MethodPut, "/api/v2/column/", `{"id": 1, "name": "Fertig"}`,
			map[string]error{"GetColumnByID": errDB}, http.StatusInternalServerError},

		// DELETE /api/v2/column/
		{"DELETE: kaputtes JSON", http.MethodDelete, "/api/v2/column/", `{`,
			nil, http.StatusBadRequest},
		{"DELETE: id fehlt", http.MethodDelete, "/api/v2/column/", `{}`,
			nil, http.StatusBadRequest},
		{"DELETE: unbekannte Spalte", http.MethodDelete, "/api/v2/column/", `{"id": 99}`,
			nil, http.StatusNotFound},
		{"DELETE: DeleteColumn schlägt fehl", http.MethodDelete, "/api/v2/column/", `{"id": 1}`,
			map[string]error{"DeleteColumn": errDB}, http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, store := newTestServer(t)
			store.failOn = tt.failOn
			before := len(store.columns)

			rec := doRequest(srv, tt.method, tt.path, tt.body)

			if rec.Code != tt.wantStatus {
				t.Errorf("Status = %d, want %d (Body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			// Fehler müssen einheitlich als {"error": "..."} kommen
			var body map[string]string
			decodeBody(t, rec, &body)
			if body["error"] == "" {
				t.Errorf(`Antwort hat kein "error"-Feld: %v`, body)
			}

			// Bei einem Fehler darf keine Spalte dazukommen oder verschwinden
			if len(store.columns) != before {
				t.Errorf("Anzahl Spalten hat sich geändert: %d → %d", before, len(store.columns))
			}
		})
	}
}
