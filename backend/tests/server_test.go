package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"Uebungsprojekt/backend/internal"
)

// --- Hilfsfunktionen ---

// newTestServer baut den echten Router mit einem frischen Mock-Store.
// Jeder Test bekommt seinen eigenen Server, damit die Tests unabhängig voneinander sind.
func newTestServer(t *testing.T) (http.Handler, *mockStore) {
	t.Helper()
	store := newMockStore()
	return internal.PrepareServer("", store), store
}

// doRequest schickt eine Anfrage mit (optionalem) JSON-Body an den Server.
func doRequest(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// decodeBody liest die JSON-Antwort in dst.
func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(dst); err != nil {
		t.Fatalf("Antwort ist kein gültiges JSON: %v", err)
	}
}

// --- GET /api/v2/column/{boardId} ---

func TestGetColumns(t *testing.T) {
	srv, _ := newTestServer(t)

	rec := doRequest(srv, http.MethodGet, "/api/v2/column/1", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var cols []internal.Column
	decodeBody(t, rec, &cols)
	if len(cols) != 2 {
		t.Fatalf("%d Spalten bekommen, want 2", len(cols))
	}
	// Spalten müssen nach Position sortiert sein
	if cols[0].Name != "To Do" || cols[1].Name != "Done" {
		t.Errorf("falsche Reihenfolge: %+v", cols)
	}
}

func TestGetColumnsEmptyBoard(t *testing.T) {
	srv, _ := newTestServer(t)

	rec := doRequest(srv, http.MethodGet, "/api/v2/column/42", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, want %d", rec.Code, http.StatusOK)
	}
	// Leere Liste muss als [] kommen, nicht als null
	if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
		t.Errorf("Body = %q, want %q", body, "[]")
	}
}

// --- POST /api/v2/column/ ---

func TestCreateColumn(t *testing.T) {
	srv, store := newTestServer(t)

	rec := doRequest(srv, http.MethodPost, "/api/v2/column/",
		`{"board_id": 1, "name": "  Ideen  ", "position": 3}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Status = %d, want %d", rec.Code, http.StatusCreated)
	}

	var col internal.Column
	decodeBody(t, rec, &col)
	want := internal.Column{ID: 3, BoardID: 1, Name: "Ideen", Position: 3}
	if col != want {
		t.Errorf("Antwort = %+v, want %+v", col, want)
	}
	if store.columns[3] != want {
		t.Errorf("gespeicherte Spalte = %+v, want %+v", store.columns[3], want)
	}
}

// --- PUT /api/v2/column/ ---

func TestUpdateColumn(t *testing.T) {
	srv, store := newTestServer(t)

	rec := doRequest(srv, http.MethodPut, "/api/v2/column/",
		`{"id": 2, "name": "Fertig", "position": 5}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, want %d", rec.Code, http.StatusOK)
	}

	var col internal.Column
	decodeBody(t, rec, &col)
	// board_id kommt nicht im Body mit, muss aber in der Antwort stehen
	want := internal.Column{ID: 2, BoardID: 1, Name: "Fertig", Position: 5}
	if col != want {
		t.Errorf("Antwort = %+v, want %+v", col, want)
	}
	if store.columns[2] != want {
		t.Errorf("gespeicherte Spalte = %+v, want %+v", store.columns[2], want)
	}
}

// --- DELETE /api/v2/column/ ---

func TestDeleteColumn(t *testing.T) {
	srv, store := newTestServer(t)

	rec := doRequest(srv, http.MethodDelete, "/api/v2/column/", `{"id": 2}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("Status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("204 darf keinen Body haben, bekommen: %q", rec.Body.String())
	}
	if _, ok := store.columns[2]; ok {
		t.Error("Spalte wurde nicht gelöscht")
	}
}
