package tests

import (
	"net/http"
	"testing"

	"Uebungsprojekt/backend/internal"
)

// --- GET /api/v2/boards ---

func TestListBoardsOnlyOwn(t *testing.T) {
	env := newTestEnv(t)

	// "test" sieht Board 1 und 3, aber nicht Annas Board 2
	rec := env.do(http.MethodGet, "/api/v2/boards", "")
	wantStatus(t, rec, http.StatusOK)
	var boards []internal.Board
	decodeBody(t, rec, &boards)
	if len(boards) != 2 || boards[0].ID != 1 || boards[1].ID != 3 {
		t.Errorf("test sieht %+v, want Board 1 und 3", boards)
	}

	// "anna" sieht nur Board 2
	rec = doRequest(env.h, http.MethodGet, "/api/v2/boards", "", env.annaToken)
	wantStatus(t, rec, http.StatusOK)
	boards = nil
	decodeBody(t, rec, &boards)
	if len(boards) != 1 || boards[0].ID != 2 {
		t.Errorf("anna sieht %+v, want nur Board 2", boards)
	}
}

// --- GET /api/v2/board/{boardId} ---

func TestGetBoard(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodGet, "/api/v2/board/1", "")

	wantStatus(t, rec, http.StatusOK)
	var board internal.Board
	decodeBody(t, rec, &board)
	if board != env.store.boards[1] {
		t.Errorf("Board = %+v, want %+v", board, env.store.boards[1])
	}
}

// --- POST /api/v2/board/ ---

func TestCreateBoard(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodPost, "/api/v2/board/", `{"name": "  Uni  "}`)

	wantStatus(t, rec, http.StatusCreated)
	var board internal.Board
	decodeBody(t, rec, &board)
	// Besitzer kommt aus dem Token, nicht aus dem Body
	want := internal.Board{ID: 4, UserID: 1, Name: "Uni"}
	if board != want {
		t.Errorf("Antwort = %+v, want %+v", board, want)
	}
	if env.store.boards[4] != want {
		t.Errorf("gespeichert = %+v, want %+v", env.store.boards[4], want)
	}
}

func TestCreateBoardIgnoresUserIDInBody(t *testing.T) {
	env := newTestEnv(t)

	// Versuch, ein Board für anna anzulegen → muss trotzdem "test" gehören
	rec := env.do(http.MethodPost, "/api/v2/board/", `{"name": "Trick", "user_id": 2}`)

	wantStatus(t, rec, http.StatusCreated)
	if got := env.store.boards[4].UserID; got != 1 {
		t.Errorf("Board gehört Nutzer %d, want 1", got)
	}
}

// --- PUT /api/v2/board/ ---

func TestUpdateBoard(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodPut, "/api/v2/board/", `{"id": 1, "name": "Umbenannt"}`)

	wantStatus(t, rec, http.StatusOK)
	var board internal.Board
	decodeBody(t, rec, &board)
	if board.ID != 1 || board.Name != "Umbenannt" {
		t.Errorf("Antwort = %+v", board)
	}
	want := internal.Board{ID: 1, UserID: 1, Name: "Umbenannt"}
	if env.store.boards[1] != want {
		t.Errorf("gespeichert = %+v, want %+v", env.store.boards[1], want)
	}
}

// --- DELETE /api/v2/board/ ---

func TestDeleteBoard(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodDelete, "/api/v2/board/", `{"id": 1}`)

	wantStatus(t, rec, http.StatusNoContent)
	if _, ok := env.store.boards[1]; ok {
		t.Error("Board wurde nicht gelöscht")
	}
	// CASCADE: Spalten und Karten des Boards sind mit weg
	if len(env.store.columns) != 1 || len(env.store.cards) != 1 {
		t.Errorf("übrig: %d Spalten, %d Karten, want nur Annas (1/1)", len(env.store.columns), len(env.store.cards))
	}
}

// --- Fehlerzweige ---

func TestBoardErrors(t *testing.T) {
	runErrorCases(t, []errCase{
		// GET /api/v2/boards
		{"LIST: ListBoards schlägt fehl", http.MethodGet, "/api/v2/boards", "",
			map[string]error{"ListBoards": errDB}, http.StatusInternalServerError},

		// GET /api/v2/board/{boardId}
		{"GET: ungültige boardId", http.MethodGet, "/api/v2/board/abc", "",
			nil, http.StatusBadRequest},
		{"GET: unbekanntes Board", http.MethodGet, "/api/v2/board/99", "",
			nil, http.StatusNotFound},
		{"GET: fremdes Board", http.MethodGet, "/api/v2/board/2", "",
			nil, http.StatusNotFound},
		{"GET: GetBoardByID schlägt fehl", http.MethodGet, "/api/v2/board/1", "",
			map[string]error{"GetBoardByID": errDB}, http.StatusInternalServerError},

		// POST /api/v2/board/
		{"POST: kaputtes JSON", http.MethodPost, "/api/v2/board/", `{"name"`,
			nil, http.StatusBadRequest},
		{"POST: name fehlt", http.MethodPost, "/api/v2/board/", `{"name": "   "}`,
			nil, http.StatusBadRequest},
		{"POST: CreateBoard schlägt fehl", http.MethodPost, "/api/v2/board/", `{"name": "Uni"}`,
			map[string]error{"CreateBoard": errDB}, http.StatusInternalServerError},

		// PUT /api/v2/board/
		{"PUT: kaputtes JSON", http.MethodPut, "/api/v2/board/", `[]`,
			nil, http.StatusBadRequest},
		{"PUT: id fehlt", http.MethodPut, "/api/v2/board/", `{"name": "Neu"}`,
			nil, http.StatusBadRequest},
		{"PUT: name fehlt", http.MethodPut, "/api/v2/board/", `{"id": 1}`,
			nil, http.StatusBadRequest},
		{"PUT: unbekanntes Board", http.MethodPut, "/api/v2/board/", `{"id": 99, "name": "Neu"}`,
			nil, http.StatusNotFound},
		{"PUT: fremdes Board", http.MethodPut, "/api/v2/board/", `{"id": 2, "name": "Gehackt"}`,
			nil, http.StatusNotFound},
		{"PUT: UpdateBoard schlägt fehl", http.MethodPut, "/api/v2/board/", `{"id": 1, "name": "Neu"}`,
			map[string]error{"UpdateBoard": errDB}, http.StatusInternalServerError},

		// DELETE /api/v2/board/
		{"DELETE: kaputtes JSON", http.MethodDelete, "/api/v2/board/", `{`,
			nil, http.StatusBadRequest},
		{"DELETE: id fehlt", http.MethodDelete, "/api/v2/board/", `{}`,
			nil, http.StatusBadRequest},
		{"DELETE: unbekanntes Board", http.MethodDelete, "/api/v2/board/", `{"id": 99}`,
			nil, http.StatusNotFound},
		{"DELETE: fremdes Board", http.MethodDelete, "/api/v2/board/", `{"id": 2}`,
			nil, http.StatusNotFound},
		{"DELETE: DeleteBoard schlägt fehl", http.MethodDelete, "/api/v2/board/", `{"id": 1}`,
			map[string]error{"DeleteBoard": errDB}, http.StatusInternalServerError},
	})
}
