package tests

import (
	"errors"
	"maps"
	"net/http"
	"reflect"
	"testing"

	"Uebungsprojekt/backend/internal"
)

// errDB simuliert einen beliebigen Datenbankfehler.
var errDB = errors.New("db kaputt")

// errCase beschreibt eine Anfrage, die mit einem Fehler enden muss.
// Alle Anfragen laufen als Nutzer "test". Fremde Daten sind die von "anna":
// Board 2, Spalte 3, Karte 2.
type errCase struct {
	name       string
	method     string
	path       string
	body       string
	failOn     map[string]error
	wantStatus int
}

// snapshot ist eine Kopie aller Daten im Mock.
type snapshot struct {
	users   map[int]internal.User
	boards  map[int]internal.Board
	columns map[int]internal.Column
	cards   map[int]internal.Card
}

func (m *mockStore) snapshot() snapshot {
	return snapshot{maps.Clone(m.users), maps.Clone(m.boards), maps.Clone(m.columns), maps.Clone(m.cards)}
}

// runErrorCases führt alle Fälle aus und prüft jeweils:
//  1. den Statuscode,
//  2. dass der Fehler als {"error": "..."} kommt,
//  3. dass sich im Store NICHTS geändert hat.
func runErrorCases(t *testing.T, cases []errCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestEnv(t)
			env.store.failOn = tc.failOn
			before := env.store.snapshot()

			rec := env.do(tc.method, tc.path, tc.body)

			if rec.Code != tc.wantStatus {
				t.Errorf("Status = %d, want %d (Body: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}

			var body map[string]string
			decodeBody(t, rec, &body)
			if body["error"] == "" {
				t.Errorf(`Antwort hat kein "error"-Feld: %v`, body)
			}

			if after := env.store.snapshot(); !reflect.DeepEqual(before, after) {
				t.Errorf("Daten wurden trotz Fehler verändert:\nvorher:  %+v\nnachher: %+v", before, after)
			}
		})
	}
}

// --- Spalten: Fehlerzweige ---

func TestColumnErrors(t *testing.T) {
	runErrorCases(t, []errCase{
		// GET /api/v2/column/{boardId}
		{"GET: ungültige boardId", http.MethodGet, "/api/v2/column/abc", "",
			nil, http.StatusBadRequest},
		{"GET: unbekanntes Board", http.MethodGet, "/api/v2/column/99", "",
			nil, http.StatusNotFound},
		{"GET: fremdes Board", http.MethodGet, "/api/v2/column/2", "",
			nil, http.StatusNotFound},
		{"GET: GetColumnsByBoardID schlägt fehl", http.MethodGet, "/api/v2/column/1", "",
			map[string]error{"GetColumnsByBoardID": errDB}, http.StatusInternalServerError},
		{"GET: GetBoardByID schlägt fehl", http.MethodGet, "/api/v2/column/1", "",
			map[string]error{"GetBoardByID": errDB}, http.StatusInternalServerError},

		// POST /api/v2/column/
		{"POST: kaputtes JSON", http.MethodPost, "/api/v2/column/", `{"board_id": `,
			nil, http.StatusBadRequest},
		{"POST: name fehlt", http.MethodPost, "/api/v2/column/", `{"board_id": 1, "name": "   "}`,
			nil, http.StatusBadRequest},
		{"POST: board_id fehlt", http.MethodPost, "/api/v2/column/", `{"name": "Ideen"}`,
			nil, http.StatusBadRequest},
		{"POST: unbekanntes Board", http.MethodPost, "/api/v2/column/", `{"board_id": 99, "name": "Ideen"}`,
			nil, http.StatusNotFound},
		{"POST: in fremdes Board", http.MethodPost, "/api/v2/column/", `{"board_id": 2, "name": "Hack"}`,
			nil, http.StatusNotFound},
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
		{"PUT: fremde Spalte", http.MethodPut, "/api/v2/column/", `{"id": 3, "name": "Hack"}`,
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
		{"DELETE: fremde Spalte", http.MethodDelete, "/api/v2/column/", `{"id": 3}`,
			nil, http.StatusNotFound},
		{"DELETE: DeleteColumn schlägt fehl", http.MethodDelete, "/api/v2/column/", `{"id": 1}`,
			map[string]error{"DeleteColumn": errDB}, http.StatusInternalServerError},
	})
}
