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

var testSecret = []byte("test-secret-nur-fuer-tests")

// testEnv bündelt alles, was ein Test braucht.
type testEnv struct {
	t         *testing.T
	h         http.Handler
	store     *mockStore
	token     string // Token von Nutzer "test" (besitzt Board 1 und 3)
	annaToken string // Token von Nutzer "anna" (besitzt Board 2)
}

// newTestEnv baut den echten Router mit einem frischen Mock-Store und loggt beide Testnutzer ein.
// Jeder Test bekommt seine eigene Umgebung, damit die Tests unabhängig voneinander sind.
func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	store := newMockStore()
	env := &testEnv{t: t, h: internal.PrepareServer("", store, testSecret), store: store}
	env.token = env.login(testUser, testPassword)
	env.annaToken = env.login(annaUser, annaPassword)
	return env
}

// login holt über POST /auth/login ein echtes Token.
func (e *testEnv) login(username, password string) string {
	e.t.Helper()
	body, _ := json.Marshal(map[string]string{"username": username, "password": password})
	rec := doRequest(e.h, http.MethodPost, "/api/v2/auth/login", string(body), "")
	if rec.Code != http.StatusOK {
		e.t.Fatalf("Login als %q fehlgeschlagen: %d %s", username, rec.Code, rec.Body.String())
	}
	var resp internal.LoginResponse
	decodeBody(e.t, rec, &resp)
	return resp.Token
}

// do schickt eine Anfrage als Nutzer "test".
func (e *testEnv) do(method, path, body string) *httptest.ResponseRecorder {
	return doRequest(e.h, method, path, body, e.token)
}

// doRequest schickt eine Anfrage mit (optionalem) JSON-Body und (optionalem) Token.
func doRequest(h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// decodeBody liest die JSON-Antwort in dst.
func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(dst); err != nil {
		t.Fatalf("Antwort ist kein gültiges JSON: %v (Body: %q)", err, rec.Body.String())
	}
}

// wantStatus bricht den Test ab, wenn der Statuscode nicht stimmt.
func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("Status = %d, want %d (Body: %s)", rec.Code, want, rec.Body.String())
	}
}

// --- GET /api/v2/column/{boardId} ---

func TestGetColumns(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodGet, "/api/v2/column/1", "")

	wantStatus(t, rec, http.StatusOK)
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
	env := newTestEnv(t)

	rec := env.do(http.MethodGet, "/api/v2/column/3", "")

	wantStatus(t, rec, http.StatusOK)
	// Leere Liste muss als [] kommen, nicht als null
	if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
		t.Errorf("Body = %q, want %q", body, "[]")
	}
}

// --- POST /api/v2/column/ ---

func TestCreateColumn(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodPost, "/api/v2/column/",
		`{"board_id": 1, "name": "  Ideen  ", "position": 3}`)

	wantStatus(t, rec, http.StatusCreated)
	var col internal.Column
	decodeBody(t, rec, &col)
	want := internal.Column{ID: 4, BoardID: 1, Name: "Ideen", Position: 3}
	if col != want {
		t.Errorf("Antwort = %+v, want %+v", col, want)
	}
	if env.store.columns[4] != want {
		t.Errorf("gespeicherte Spalte = %+v, want %+v", env.store.columns[4], want)
	}
}

// --- PUT /api/v2/column/ ---

func TestUpdateColumn(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodPut, "/api/v2/column/",
		`{"id": 2, "name": "Fertig", "position": 5}`)

	wantStatus(t, rec, http.StatusOK)
	var col internal.Column
	decodeBody(t, rec, &col)
	// board_id kommt nicht im Body mit, muss aber in der Antwort stehen
	want := internal.Column{ID: 2, BoardID: 1, Name: "Fertig", Position: 5}
	if col != want {
		t.Errorf("Antwort = %+v, want %+v", col, want)
	}
	if env.store.columns[2] != want {
		t.Errorf("gespeicherte Spalte = %+v, want %+v", env.store.columns[2], want)
	}
}

// --- DELETE /api/v2/column/ ---

func TestDeleteColumn(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodDelete, "/api/v2/column/", `{"id": 1}`)

	wantStatus(t, rec, http.StatusNoContent)
	if rec.Body.Len() != 0 {
		t.Errorf("204 darf keinen Body haben, bekommen: %q", rec.Body.String())
	}
	if _, ok := env.store.columns[1]; ok {
		t.Error("Spalte wurde nicht gelöscht")
	}
	if _, ok := env.store.cards[1]; ok {
		t.Error("Karte der Spalte wurde nicht mitgelöscht")
	}
}
