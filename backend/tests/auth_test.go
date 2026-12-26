package tests

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"Uebungsprojekt/backend/internal"
)

// --- POST /api/v2/auth/register ---

func TestRegister(t *testing.T) {
	env := newTestEnv(t)

	rec := doRequest(env.h, http.MethodPost, "/api/v2/auth/register",
		`{"username": "  bob  ", "password": "sicher123"}`, "")

	wantStatus(t, rec, http.StatusCreated)

	// 🙈 Der Hash darf nie in der Antwort stehen
	if strings.Contains(rec.Body.String(), "password") || strings.Contains(rec.Body.String(), "$2") {
		t.Errorf("Antwort verrät Passwort/Hash: %s", rec.Body.String())
	}

	var user internal.User
	decodeBody(t, rec, &user)
	if user.ID != 3 || user.Username != "bob" {
		t.Errorf("Antwort = %+v, want ID 3 und Username \"bob\" (getrimmt)", user)
	}

	// Gespeichert wird ein bcrypt-Hash, nicht das Klartext-Passwort
	stored := env.store.users[3]
	if stored.PasswordHash == "sicher123" {
		t.Fatal("Passwort wurde im Klartext gespeichert")
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("sicher123")) != nil {
		t.Error("gespeicherter Hash passt nicht zum Passwort")
	}
}

func TestRegisterThenLogin(t *testing.T) {
	env := newTestEnv(t)

	rec := doRequest(env.h, http.MethodPost, "/api/v2/auth/register",
		`{"username": "bob", "password": "sicher123"}`, "")
	wantStatus(t, rec, http.StatusCreated)

	// Der neue Nutzer kann sich einloggen und hat noch keine Boards
	token := env.login("bob", "sicher123")
	rec = doRequest(env.h, http.MethodGet, "/api/v2/boards", "", token)
	wantStatus(t, rec, http.StatusOK)
	if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
		t.Errorf("neuer Nutzer sieht Boards: %s", body)
	}
}

func TestRegisterErrors(t *testing.T) {
	runErrorCases(t, []errCase{
		{"kaputtes JSON", http.MethodPost, "/api/v2/auth/register", `{`,
			nil, http.StatusBadRequest},
		{"Benutzername zu kurz", http.MethodPost, "/api/v2/auth/register", `{"username": "ab", "password": "sicher123"}`,
			nil, http.StatusBadRequest},
		{"Benutzername nur Leerzeichen", http.MethodPost, "/api/v2/auth/register", `{"username": "     ", "password": "sicher123"}`,
			nil, http.StatusBadRequest},
		{"Passwort zu kurz", http.MethodPost, "/api/v2/auth/register", `{"username": "bob", "password": "kurz"}`,
			nil, http.StatusBadRequest},
		{"Name schon vergeben", http.MethodPost, "/api/v2/auth/register", `{"username": "anna", "password": "andersrum1"}`,
			nil, http.StatusConflict},
		{"UserExists schlägt fehl", http.MethodPost, "/api/v2/auth/register", `{"username": "bob", "password": "sicher123"}`,
			map[string]error{"UserExists": errDB}, http.StatusInternalServerError},
		{"CreateUser schlägt fehl", http.MethodPost, "/api/v2/auth/register", `{"username": "bob", "password": "sicher123"}`,
			map[string]error{"CreateUser": errDB}, http.StatusInternalServerError},
	})
}

// --- POST /api/v2/auth/login ---

func TestLogin(t *testing.T) {
	env := newTestEnv(t)

	rec := doRequest(env.h, http.MethodPost, "/api/v2/auth/login",
		`{"username": "test", "password": "password123"}`, "")

	wantStatus(t, rec, http.StatusOK)
	var resp internal.LoginResponse
	decodeBody(t, rec, &resp)
	if resp.Token == "" {
		t.Error("kein Token in der Antwort")
	}
	if resp.User.ID != 1 || resp.User.Username != testUser {
		t.Errorf("User = %+v, want ID 1 / %q", resp.User, testUser)
	}
	if resp.User.PasswordHash != "" {
		t.Error("Hash steht in der Login-Antwort")
	}
}

func TestLoginErrors(t *testing.T) {
	runErrorCases(t, []errCase{
		{"kaputtes JSON", http.MethodPost, "/api/v2/auth/login", `{"username": `,
			nil, http.StatusBadRequest},
		{"falsches Passwort", http.MethodPost, "/api/v2/auth/login", `{"username": "test", "password": "falsch123"}`,
			nil, http.StatusUnauthorized},
		{"unbekannter Nutzer", http.MethodPost, "/api/v2/auth/login", `{"username": "niemand", "password": "password123"}`,
			nil, http.StatusUnauthorized},
		{"leere Felder", http.MethodPost, "/api/v2/auth/login", `{}`,
			nil, http.StatusUnauthorized},
		{"GetUserByUsername schlägt fehl", http.MethodPost, "/api/v2/auth/login", `{"username": "test", "password": "password123"}`,
			map[string]error{"GetUserByUsername": errDB}, http.StatusInternalServerError},
	})
}

// 🤫 "Nutzer unbekannt" und "Passwort falsch" müssen gleich aussehen,
// sonst kann man ausprobieren, welche Benutzernamen es gibt.
func TestLoginSameMessageForUnknownUserAndWrongPassword(t *testing.T) {
	env := newTestEnv(t)

	wrongPw := doRequest(env.h, http.MethodPost, "/api/v2/auth/login", `{"username": "test", "password": "falsch123"}`, "")
	unknown := doRequest(env.h, http.MethodPost, "/api/v2/auth/login", `{"username": "niemand", "password": "falsch123"}`, "")

	if wrongPw.Body.String() != unknown.Body.String() {
		t.Errorf("unterschiedliche Antworten:\n falsches Passwort: %s\n unbekannter Nutzer: %s",
			wrongPw.Body.String(), unknown.Body.String())
	}
}

// --- GET /api/v2/auth/verify ---

func TestVerify(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodGet, "/api/v2/auth/verify", "")

	wantStatus(t, rec, http.StatusOK)
	var user internal.User
	decodeBody(t, rec, &user)
	if user.ID != 1 || user.Username != testUser {
		t.Errorf("User = %+v, want ID 1 / %q", user, testUser)
	}
}

func TestVerifyDeletedUser(t *testing.T) {
	env := newTestEnv(t)
	delete(env.store.users, 1) // Token ist noch gültig, Nutzer aber weg

	rec := env.do(http.MethodGet, "/api/v2/auth/verify", "")

	wantStatus(t, rec, http.StatusUnauthorized)
}

// --- Token-Prüfung (requireAuth) ---

func TestInvalidTokens(t *testing.T) {
	env := newTestEnv(t)

	// Token von einem Server mit ANDEREM Secret → Signatur passt nicht
	otherStore := newMockStore()
	other := &testEnv{t: t, h: internal.PrepareServer("", otherStore, []byte("anderes-secret")), store: otherStore}
	foreignToken := other.login(testUser, testPassword)

	// Gültiges Token, aber ein Zeichen in der Signatur verändert
	tampered := env.token[:len(env.token)-1] + flip(env.token[len(env.token)-1])

	tests := []struct {
		name   string
		header string
	}{
		{"kein Header", ""},
		{"ohne Bearer-Präfix", env.token},
		{"falsches Schema", "Basic " + env.token},
		{"nur Bearer", "Bearer "},
		{"ohne Punkt", "Bearer abc"},
		{"kein base64", "Bearer !!!.abc"},
		{"gefälschte Signatur", "Bearer MTo5OTk5OTk5OTk5.falsch"},
		{"Signatur verändert", "Bearer " + tampered},
		{"anderes Secret", "Bearer " + foreignToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := doRequestWithHeader(env, http.MethodGet, "/api/v2/auth/verify", tt.header)
			wantStatus(t, req, http.StatusUnauthorized)
		})
	}
}

// flip ändert ein Zeichen, damit die Signatur ungültig wird.
func flip(c byte) string {
	if c == 'A' {
		return "B"
	}
	return "A"
}

// Alle geschützten Routen müssen ohne Token mit 401 antworten
// und dürfen dabei nichts verändern.
func TestProtectedRoutesRequireToken(t *testing.T) {
	routes := []struct{ method, path, body string }{
		{http.MethodGet, "/api/v2/auth/verify", ""},
		{http.MethodGet, "/api/v2/boards", ""},
		{http.MethodGet, "/api/v2/board/1", ""},
		{http.MethodPost, "/api/v2/board/", `{"name": "x"}`},
		{http.MethodPut, "/api/v2/board/", `{"id": 1, "name": "x"}`},
		{http.MethodDelete, "/api/v2/board/", `{"id": 1}`},
		{http.MethodGet, "/api/v2/column/1", ""},
		{http.MethodPost, "/api/v2/column/", `{"board_id": 1, "name": "x"}`},
		{http.MethodPut, "/api/v2/column/", `{"id": 1, "name": "x"}`},
		{http.MethodDelete, "/api/v2/column/", `{"id": 1}`},
		{http.MethodGet, "/api/v2/card/1", ""},
		{http.MethodPost, "/api/v2/card/", `{"column_id": 1, "title": "x"}`},
		{http.MethodPut, "/api/v2/card/", `{"id": 1, "column_id": 1, "title": "x", "position": 1}`},
		{http.MethodDelete, "/api/v2/card/", `{"id": 1}`},
	}

	for _, rt := range routes {
		t.Run(rt.method+" "+rt.path, func(t *testing.T) {
			env := newTestEnv(t)
			before := env.store.snapshot()

			rec := doRequest(env.h, rt.method, rt.path, rt.body, "")

			wantStatus(t, rec, http.StatusUnauthorized)
			if after := env.store.snapshot(); !reflect.DeepEqual(before, after) {
				t.Error("Daten wurden ohne Login verändert")
			}
		})
	}
}

// doRequestWithHeader setzt den Authorization-Header genau so, wie angegeben.
func doRequestWithHeader(env *testEnv, method, path, authHeader string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rec := httptest.NewRecorder()
	env.h.ServeHTTP(rec, req)
	return rec
}
