package internal

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type CreateBoardRequest struct {
	Name string `json:"name"`
}

type UpdateBoardRequest struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// GET /api/v2/boards   → alle Boards (Übersichtsseite)
// listBoards godoc
// @Summary      Alle Boards
// @Tags         boards
// @Produce      json
// @Success      200      {array}   Board
// @Failure      400      {object}  ErrorResponse
// @Router       /boards [get]
func (s *Server) listBoards(w http.ResponseWriter, r *http.Request) {
	boards, err := s.store.ListBoards(r.Context(), userIDFrom(r))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if boards == nil {
		boards = []Board{}
	}
	writeJSON(w, http.StatusOK, boards)
}

// GET /api/v2/board/{boardId}   → ein Board
// getBoard godoc
// @Summary      Ein Board
// @Tags         boards
// @Produce      json
// @Param        boardId  path      int  true  "Board-ID"
// @Success      200      {object}   Board
// @Failure      400      {object}  ErrorResponse
// @Router       /board/{boardId} [get]
func (s *Server) getBoard(w http.ResponseWriter, r *http.Request) {
	boardID, err := strconv.Atoi(chi.URLParam(r, "boardId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültige boardId")
		return
	}
	ctx := r.Context()
	userID := userIDFrom(r)

	// 1. Ist das Board meins? (unbekannt oder fremd → 404)
	if err := s.checkBoard(ctx, userID, boardID); err != nil {
		writeStoreError(w, err)
		return
	}

	// 2. Erst dann laden
	board, err := s.store.GetBoardByID(ctx, boardID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

// POST /api/v2/board/   Body: {"name": "Uni"}
// createBoard godoc
// @Summary      Board anlegen
// @Tags         boards
// @Produce      json
// @Param        request  body      CreateBoardRequest  true  "Neues Board"
// @Success      201      {object}  Board
// @Failure      400      {object}  ErrorResponse
// @Router       /board/ [post]
func (s *Server) createBoard(w http.ResponseWriter, r *http.Request) {
	var req CreateBoardRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültiger JSON-Body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name ist Pflicht")
		return
	}

	board, err := s.store.CreateBoard(r.Context(), userIDFrom(r), req.Name)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, board)
}

// PUT /api/v2/board/   Body: {"id": 2, "name": "Uni (WS 26/27)"}   → umbenennen
// updateBoard godoc
// @Summary      Board umbenennen
// @Tags         boards
// @Produce      json
// @Param        request  body      UpdateBoardRequest  true  "Board"
// @Success      200      {object}   Board
// @Failure      400      {object}  ErrorResponse
// @Failure      404      {object}  ErrorResponse
// @Router       /board/ [put]
func (s *Server) updateBoard(w http.ResponseWriter, r *http.Request) {
	var req UpdateBoardRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültiger JSON-Body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.ID <= 0 || req.Name == "" {
		writeError(w, http.StatusBadRequest, "id und name sind Pflicht")
		return
	}

	ctx := r.Context()
	userID := userIDFrom(r)

	// 1. Ist das Board meins? Erst prüfen, DANN ändern
	if err := s.checkBoard(ctx, userID, req.ID); err != nil {
		writeStoreError(w, err)
		return
	}

	// 2. Umbenennen
	board := Board{ID: req.ID, UserID: userID, Name: req.Name}
	if err := s.store.UpdateBoard(ctx, board); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

// DELETE /api/v2/board/   Body: {"id": 2}   → Board + Spalten + Karten (CASCADE 🌊)
// deleteBoard godoc
// @Summary      Board löschen
// @Tags         boards
// @Produce      json
// @Param        request  body      DeleteRequest  true  "ID"
// @Success      204      "gelöscht"
// @Failure      400      {object}  ErrorResponse
// @Failure      404      {object}  ErrorResponse
// @Router       /board/ [delete]
func (s *Server) deleteBoard(w http.ResponseWriter, r *http.Request) {
	var req DeleteRequest
	if err := decodeJSON(r, &req); err != nil || req.ID <= 0 {
		writeError(w, http.StatusBadRequest, "id fehlt oder ist ungültig")
		return
	}
	ctx := r.Context()
	userID := userIDFrom(r)

	// 1. Ist das Board meins? Erst prüfen, DANN löschen
	if err := s.checkBoard(ctx, userID, req.ID); err != nil {
		writeStoreError(w, err)
		return
	}

	// 2. Löschen
	if err := s.store.DeleteBoard(ctx, req.ID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
