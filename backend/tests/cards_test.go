package tests

import (
	"net/http"
	"strings"
	"testing"

	"Uebungsprojekt/backend/internal"
)

// --- GET /api/v2/card/{columnId} ---

func TestGetCards(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodGet, "/api/v2/card/1", "")

	wantStatus(t, rec, http.StatusOK)
	var cards []internal.Card
	decodeBody(t, rec, &cards)
	if len(cards) != 1 || cards[0] != env.store.cards[1] {
		t.Errorf("Karten = %+v, want nur Karte 1", cards)
	}
}

func TestGetCardsEmptyColumn(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodGet, "/api/v2/card/2", "")

	wantStatus(t, rec, http.StatusOK)
	if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
		t.Errorf("Body = %q, want %q", body, "[]")
	}
}

// --- POST /api/v2/card/ ---

func TestCreateCard(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		wantPosition int
	}{
		{"ohne Position → ans Ende", `{"column_id": 1, "title": " Neu ", "description": " Text "}`, 2},
		{"mit Position", `{"column_id": 1, "title": "Neu", "description": "Text", "position": 7}`, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv(t)

			rec := env.do(http.MethodPost, "/api/v2/card/", tt.body)

			wantStatus(t, rec, http.StatusCreated)
			var card internal.Card
			decodeBody(t, rec, &card)
			want := internal.Card{ID: 3, ColumnID: 1, Title: "Neu", Description: "Text", Position: tt.wantPosition}
			if card != want {
				t.Errorf("Antwort = %+v, want %+v", card, want)
			}
			if env.store.cards[3] != want {
				t.Errorf("gespeichert = %+v, want %+v", env.store.cards[3], want)
			}
		})
	}
}

// --- PUT /api/v2/card/ ---

func TestUpdateCardMoveToOtherColumn(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodPut, "/api/v2/card/",
		`{"id": 1, "column_id": 2, "title": "Erledigt", "description": "fertig", "position": 1}`)

	wantStatus(t, rec, http.StatusOK)
	want := internal.Card{ID: 1, ColumnID: 2, Title: "Erledigt", Description: "fertig", Position: 1}
	var card internal.Card
	decodeBody(t, rec, &card)
	if card != want {
		t.Errorf("Antwort = %+v, want %+v", card, want)
	}
	if env.store.cards[1] != want {
		t.Errorf("gespeichert = %+v, want %+v", env.store.cards[1], want)
	}
}

// --- DELETE /api/v2/card/ ---

func TestDeleteCard(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodDelete, "/api/v2/card/", `{"id": 1}`)

	wantStatus(t, rec, http.StatusNoContent)
	if _, ok := env.store.cards[1]; ok {
		t.Error("Karte wurde nicht gelöscht")
	}
}

// --- Fehlerzweige ---

func TestCardErrors(t *testing.T) {
	const ok = `{"id": 1, "column_id": 1, "title": "T", "position": 1}`

	runErrorCases(t, []errCase{
		// GET /api/v2/card/{columnId}
		{"GET: ungültige columnId", http.MethodGet, "/api/v2/card/abc", "",
			nil, http.StatusBadRequest},
		{"GET: unbekannte Spalte", http.MethodGet, "/api/v2/card/99", "",
			nil, http.StatusNotFound},
		{"GET: fremde Spalte", http.MethodGet, "/api/v2/card/3", "",
			nil, http.StatusNotFound},
		{"GET: GetCardsByColumnID schlägt fehl", http.MethodGet, "/api/v2/card/1", "",
			map[string]error{"GetCardsByColumnID": errDB}, http.StatusInternalServerError},

		// POST /api/v2/card/
		{"POST: kaputtes JSON", http.MethodPost, "/api/v2/card/", `{`,
			nil, http.StatusBadRequest},
		{"POST: title fehlt", http.MethodPost, "/api/v2/card/", `{"column_id": 1, "title": "  "}`,
			nil, http.StatusBadRequest},
		{"POST: column_id fehlt", http.MethodPost, "/api/v2/card/", `{"title": "Neu"}`,
			nil, http.StatusBadRequest},
		{"POST: unbekannte Spalte", http.MethodPost, "/api/v2/card/", `{"column_id": 99, "title": "Neu"}`,
			nil, http.StatusNotFound},
		{"POST: in fremde Spalte", http.MethodPost, "/api/v2/card/", `{"column_id": 3, "title": "Hack"}`,
			nil, http.StatusNotFound},
		{"POST: GetCardsByColumnID schlägt fehl", http.MethodPost, "/api/v2/card/", `{"column_id": 1, "title": "Neu"}`,
			map[string]error{"GetCardsByColumnID": errDB}, http.StatusInternalServerError},
		{"POST: CreateCard schlägt fehl", http.MethodPost, "/api/v2/card/", `{"column_id": 1, "title": "Neu"}`,
			map[string]error{"CreateCard": errDB}, http.StatusInternalServerError},

		// PUT /api/v2/card/
		{"PUT: kaputtes JSON", http.MethodPut, "/api/v2/card/", `nope`,
			nil, http.StatusBadRequest},
		{"PUT: id fehlt", http.MethodPut, "/api/v2/card/", `{"column_id": 1, "title": "T", "position": 1}`,
			nil, http.StatusBadRequest},
		{"PUT: column_id fehlt", http.MethodPut, "/api/v2/card/", `{"id": 1, "title": "T", "position": 1}`,
			nil, http.StatusBadRequest},
		{"PUT: title fehlt", http.MethodPut, "/api/v2/card/", `{"id": 1, "column_id": 1, "title": " ", "position": 1}`,
			nil, http.StatusBadRequest},
		{"PUT: position < 1", http.MethodPut, "/api/v2/card/", `{"id": 1, "column_id": 1, "title": "T", "position": 0}`,
			nil, http.StatusBadRequest},
		{"PUT: unbekannte Karte", http.MethodPut, "/api/v2/card/", `{"id": 99, "column_id": 1, "title": "T", "position": 1}`,
			nil, http.StatusNotFound},
		{"PUT: fremde Karte", http.MethodPut, "/api/v2/card/", `{"id": 2, "column_id": 1, "title": "Geklaut", "position": 1}`,
			nil, http.StatusNotFound},
		{"PUT: in fremde Spalte verschieben", http.MethodPut, "/api/v2/card/", `{"id": 1, "column_id": 3, "title": "T", "position": 1}`,
			nil, http.StatusBadRequest},
		{"PUT: in unbekannte Spalte verschieben", http.MethodPut, "/api/v2/card/", `{"id": 1, "column_id": 99, "title": "T", "position": 1}`,
			nil, http.StatusBadRequest},
		{"PUT: GetCardByID schlägt fehl", http.MethodPut, "/api/v2/card/", ok,
			map[string]error{"GetCardByID": errDB}, http.StatusInternalServerError},
		{"PUT: UpdateCard schlägt fehl", http.MethodPut, "/api/v2/card/", ok,
			map[string]error{"UpdateCard": errDB}, http.StatusInternalServerError},

		// DELETE /api/v2/card/
		{"DELETE: kaputtes JSON", http.MethodDelete, "/api/v2/card/", `{`,
			nil, http.StatusBadRequest},
		{"DELETE: id fehlt", http.MethodDelete, "/api/v2/card/", `{}`,
			nil, http.StatusBadRequest},
		{"DELETE: unbekannte Karte", http.MethodDelete, "/api/v2/card/", `{"id": 99}`,
			nil, http.StatusNotFound},
		{"DELETE: fremde Karte", http.MethodDelete, "/api/v2/card/", `{"id": 2}`,
			nil, http.StatusNotFound},
		{"DELETE: DeleteCard schlägt fehl", http.MethodDelete, "/api/v2/card/", `{"id": 1}`,
			map[string]error{"DeleteCard": errDB}, http.StatusInternalServerError},
	})
}
