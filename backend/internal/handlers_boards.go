package internal

import "net/http"

// GET /api/v2/boards
func (s *Server) listBoards(w http.ResponseWriter, r *http.Request) {
	boards, err := s.db.ListBoards(r.Context())
	if err != nil {
		storeError(w, err)
		return
	}
	if boards == nil {
		boards = []Board{} // leere Liste → [] statt null
	}
	writeJSON(w, http.StatusOK, boards)
}

// GET /api/v2/boards/{id}  → Board mit Spalten und Karten
func (s *Server) getBoard(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültige Board-ID")
		return
	}
	ctx := r.Context()

	board, err := s.db.GetBoardByID(ctx, id)
	if err != nil {
		storeError(w, err)
		return
	}

	cols, err := s.db.GetColumnsByBoardID(ctx, id)
	if err != nil {
		storeError(w, err)
		return
	}

	detail := BoardView{Board: board, Columns: []ColumnView{}}
	for _, c := range cols {
		cards, err := s.db.GetCardsByColumnID(ctx, c.ID)
		if err != nil {
			storeError(w, err)
			return
		}
		if cards == nil {
			cards = []Card{}
		}
		detail.Columns = append(detail.Columns, ColumnView{Column: c, Cards: cards})
	}

	writeJSON(w, http.StatusOK, detail)
}
