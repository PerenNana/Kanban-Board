package internal

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// --- 📥 Was darf im Body stehen? ---

type CreateColumnRequest struct {
	BoardID  int    `json:"board_id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

type UpdateColumnRequest struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

type DeleteRequest struct {
	ID int `json:"id"`
}

// GET /api/v2/column/{boardId}   → alle Spalten eines Boards
// getColumns godoc
// @Summary      Spalten eines Boards
// @Tags         columns
// @Produce      json
// @Param        boardId  path      int  true  "Board-ID"
// @Success      200      {array}   Column
// @Failure      400      {object}  ErrorResponse
// @Router       /column/{boardId} [get]
func (s *Server) getColumns(w http.ResponseWriter, r *http.Request) {
	// 2. ✅ Pfadparameter lesen + prüfen
	boardIDStr := chi.URLParam(r, "boardId")
	boardID, err := strconv.Atoi(boardIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültige boardId")
		return
	}

	ctx := r.Context()
	userID := userIDFrom(r)

	// 3. 🛂 Ist das Board meins?
	if err := s.checkBoard(ctx, userID, boardID); err != nil {
		writeStoreError(w, err)
		return
	}

	// 4. 🗄️ Store abfragen
	columns, err := s.store.GetColumnsByBoardID(ctx, boardID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if columns == nil {
		columns = []Column{} // [] statt null
	}

	// 5. 📤 JSON zurück
	writeJSON(w, http.StatusOK, columns)
}

// POST /api/v2/column/   Body: {"board_id": 1, "name": "Ideen", "position": 4}
// createColumn godoc
// @Summary      Spalte anlegen
// @Tags         columns
// @Accept       json
// @Produce      json
// @Param        request  body      CreateColumnRequest  true  "Neue Spalte"
// @Success      201      {object}  Column
// @Failure      400      {object}  ErrorResponse
// @Router       /column/ [post]
func (s *Server) createColumn(w http.ResponseWriter, r *http.Request) {
	var req CreateColumnRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültiger JSON-Body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.BoardID <= 0 || req.Name == "" {
		writeError(w, http.StatusBadRequest, "board_id und name sind Pflicht")
		return
	}

	ctx := r.Context()
	userID := userIDFrom(r)

	// 1. Ist das Ziel-Board meins? Erst prüfen, DANN anlegen
	if err := s.checkBoard(ctx, userID, req.BoardID); err != nil {
		writeStoreError(w, err)
		return
	}

	// 2. Anlegen
	col, err := s.store.CreateColumn(ctx, Column{
		BoardID:  req.BoardID,
		Name:     req.Name,
		Position: req.Position,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, col)
}

// PUT /api/v2/column/   Body: {"id": 3, "name": "Fertig", "position": 1}
// updateColumn godoc
// @Summary      Spalte umbenennen oder verschieben
// @Tags         columns
// @Accept       json
// @Produce      json
// @Param        request  body      UpdateColumnRequest  true  "Geänderte Spalte"
// @Success      200      {object}  Column
// @Failure      400      {object}  ErrorResponse
// @Failure      404      {object}  ErrorResponse
// @Router       /column/ [put]
func (s *Server) updateColumn(w http.ResponseWriter, r *http.Request) {
	var req UpdateColumnRequest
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

	// 1. Ist die Spalte meine? Erst prüfen, DANN ändern (unbekannt oder fremd → 404)
	if err := s.checkColumn(ctx, userID, req.ID); err != nil {
		writeStoreError(w, err)
		return
	}

	// 2. Ändern
	if err := s.store.UpdateColumn(ctx, Column{
		ID:       req.ID,
		Name:     req.Name,
		Position: req.Position,
	}); err != nil {
		writeStoreError(w, err)
		return
	}

	// 3. Aktuellen Stand zurückgeben (inkl. board_id)
	col, err := s.store.GetColumnByID(ctx, req.ID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, col)
}

// DELETE /api/v2/column/   Body: {"id": 3}
// deleteColumn godoc
// @Summary      Spalte löschen (inkl. Karten)
// @Tags         columns
// @Accept       json
// @Param        request  body      DeleteRequest  true  "ID der Spalte"
// @Success      204      "gelöscht"
// @Failure      400      {object}  ErrorResponse
// @Failure      404      {object}  ErrorResponse
// @Router       /column/ [delete]
func (s *Server) deleteColumn(w http.ResponseWriter, r *http.Request) {
	var req DeleteRequest
	if err := decodeJSON(r, &req); err != nil || req.ID <= 0 {
		writeError(w, http.StatusBadRequest, "id fehlt oder ist ungültig")
		return
	}
	ctx := r.Context()
	userID := userIDFrom(r)

	// 1. Ist die Spalte meine? Erst prüfen, DANN löschen
	if err := s.checkColumn(ctx, userID, req.ID); err != nil {
		writeStoreError(w, err)
		return
	}

	// 2. Löschen
	if err := s.store.DeleteColumn(ctx, req.ID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204: erledigt, kein Body
}
