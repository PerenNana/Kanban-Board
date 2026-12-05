package internal

import (
	"fmt"
	"net/http"
	"strings"
)

// POST /api/v2/columns/{id}/cards   Body: {"title": "...", "description": "..."}
func (s *Server) createCard(w http.ResponseWriter, r *http.Request) {
	columnID, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültige Spalten-ID")
		return
	}

	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		writeError(w, http.StatusBadRequest, "title darf nicht leer sein")
		return
	}

	ctx := r.Context()
	if _, err := s.db.GetColumnByID(ctx, columnID); err != nil {
		storeError(w, err) // Spalte unbekannt → 404
		return
	}

	cards, err := s.db.GetCardsByColumnID(ctx, columnID)
	if err != nil {
		storeError(w, err)
		return
	}

	card, err := s.db.CreateCard(ctx, Card{
		ColumnID:    columnID,
		Title:       in.Title,
		Description: strings.TrimSpace(in.Description),
		Position:    len(cards) + 1,
	})
	if err != nil {
		storeError(w, err)
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/api/v2/cards/%d", card.ID))
	writeJSON(w, http.StatusCreated, card)
}

// GET /api/v2/cards/{id}
func (s *Server) getCard(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültige Karten-ID")
		return
	}
	card, err := s.db.GetCardByID(r.Context(), id)
	if err != nil {
		storeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, card)
}

// PUT /api/v2/cards/{id}
// Body: {"title": "...", "description": "...", "column_id": 2, "position": 1}
func (s *Server) updateCard(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültige Karten-ID")
		return
	}

	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		ColumnID    int    `json:"column_id"`
		Position    int    `json:"position"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		writeError(w, http.StatusBadRequest, "title darf nicht leer sein")
		return
	}
	if in.Position < 1 {
		writeError(w, http.StatusBadRequest, "position muss >= 1 sein")
		return
	}

	ctx := r.Context()
	if _, err := s.db.GetCardByID(ctx, id); err != nil {
		storeError(w, err) // Karte unbekannt → 404
		return
	}
	if _, err := s.db.GetColumnByID(ctx, in.ColumnID); err != nil {
		writeError(w, http.StatusBadRequest, "column_id existiert nicht")
		return
	}

	card := Card{
		ID:          id,
		ColumnID:    in.ColumnID,
		Title:       in.Title,
		Description: strings.TrimSpace(in.Description),
		Position:    in.Position,
	}
	if err := s.db.UpdateCard(ctx, card); err != nil {
		storeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, card)
}

// DELETE /api/v2/cards/{id}
func (s *Server) deleteCard(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültige Karten-ID")
		return
	}
	if err := s.db.DeleteCard(r.Context(), id); err != nil {
		storeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
