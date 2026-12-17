package internal

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// --- 📥 Request-Bodies ---

type CreateCardRequest struct {
	ColumnID    int    `json:"column_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Position    int    `json:"position"`
}

type UpdateCardRequest struct {
	ID          int    `json:"id"`
	ColumnID    int    `json:"column_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Position    int    `json:"position"`
}

// GET /api/v2/card/{columnId}   → alle Karten einer Spalte
// getCards godoc
// @Summary      Karten einer Spalte
// @Tags         cards
// @Produce      json
// @Param        columnId  path     int  true  "Spalten-ID"
// @Success      200      {array}   Card
// @Failure      400      {object}  ErrorResponse
// @Router       /card/{columnId} [get]
func (s *Server) getCards(w http.ResponseWriter, r *http.Request) {
	columnID, err := strconv.Atoi(chi.URLParam(r, "columnId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültige columnId")
		return
	}
	cards, err := s.store.GetCardsByColumnID(r.Context(), columnID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if cards == nil {
		cards = []Card{}
	}
	ctx := r.Context()
	userID := userIDFrom(r)
	// 1. Ist die Karte meine?
	if err := s.checkColumn(ctx, userID, columnID); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

// POST /api/v2/card/
// Body: {"column_id": 1, "title": "Übung 6", "description": "REST-API", "position": 0}
// createCard godoc
// @Summary      Karte anlegen
// @Tags         cards
// @Produce      json
// @Param        request  body      CreateCardRequest  true  "Neue Karte"
// @Success      201      {object}   Card
// @Failure      400      {object}  ErrorResponse
// @Router       /card/ [post]
func (s *Server) createCard(w http.ResponseWriter, r *http.Request) {
	var req CreateCardRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültiger JSON-Body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.ColumnID <= 0 || req.Title == "" {
		writeError(w, http.StatusBadRequest, "column_id und title sind Pflicht")
		return
	}

	ctx := r.Context()

	if _, err := s.store.GetColumnByID(ctx, req.ColumnID); err != nil {
		writeStoreError(w, err) // Spalte gibt es nicht → 404
		return
	}

	// keine Position angegeben → ans Ende der Spalte
	if req.Position <= 0 {
		cards, err := s.store.GetCardsByColumnID(ctx, req.ColumnID)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		req.Position = len(cards) + 1
	}

	card, err := s.store.CreateCard(ctx, Card{
		ColumnID:    req.ColumnID,
		Title:       req.Title,
		Description: strings.TrimSpace(req.Description),
		Position:    req.Position,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	userID := userIDFrom(r)
	// 1. Ist die Karte meine?
	if err := s.checkColumn(ctx, userID, req.ColumnID); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, card)
}

// PUT /api/v2/card/   → ändern und/oder verschieben
// Body: {"id": 1, "column_id": 2, "title": "…", "description": "…", "position": 1}
// updateCards godoc
// @Summary      Karte ändern/verschieben
// @Tags         cards
// @Produce      json
// @Param        request  body      UpdateCardRequest  true  "Karte"
// @Success      200      {array}   Card
// @Failure      400      {object}  ErrorResponse
// @Failure      404      {object}  ErrorResponse
// @Router       /card/ [put]
func (s *Server) updateCard(w http.ResponseWriter, r *http.Request) {
	var req UpdateCardRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültiger JSON-Body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.ID <= 0 || req.ColumnID <= 0 || req.Title == "" || req.Position < 1 {
		writeError(w, http.StatusBadRequest, "id, column_id, title und position (≥ 1) sind Pflicht")
		return
	}

	ctx := r.Context()
	userID := userIDFrom(r)

	// 1. Ist die Karte meine?
	if err := s.checkCard(ctx, userID, req.ID); err != nil {
		writeStoreError(w, err)
		return
	}

	// 2. Ist die ZIEL-Spalte auch meine?
	if err := s.checkColumn(ctx, userID, req.ColumnID); err != nil {
		writeError(w, http.StatusBadRequest, "column_id existiert nicht")
		return
	}

	card := Card{
		ID:          req.ID,
		ColumnID:    req.ColumnID,
		Title:       req.Title,
		Description: strings.TrimSpace(req.Description),
		Position:    req.Position,
	}
	if err := s.store.UpdateCard(ctx, card); err != nil {
		writeStoreError(w, err) // unbekannte Karten-id → 404
		return
	}
	writeJSON(w, http.StatusOK, card)
}

// DELETE /api/v2/card/   Body: {"id": 1}
// deleteCard godoc
// @Summary      Karte löschen
// @Tags         cards
// @Produce      json
// @Param        request  body      DeleteRequest  true  "ID"
// @Success      204      "gelöscht"
// @Failure      400      {object}  ErrorResponse
// @Failure      404      {object}  ErrorResponse
// @Router       /card/ [delete]
func (s *Server) deleteCard(w http.ResponseWriter, r *http.Request) {
	var req DeleteRequest
	if err := decodeJSON(r, &req); err != nil || req.ID <= 0 {
		writeError(w, http.StatusBadRequest, "id fehlt oder ist ungültig")
		return
	}
	if err := s.store.DeleteCard(r.Context(), req.ID); err != nil {
		writeStoreError(w, err)
		return
	}
	ctx := r.Context()
	userID := userIDFrom(r)
	// 1. Ist die Karte meine?
	if err := s.checkCard(ctx, userID, req.ID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
