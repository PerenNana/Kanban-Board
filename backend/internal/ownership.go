package internal

import "context"

// 📋 Gehört das Board dem Nutzer?
func (s *Server) checkBoard(ctx context.Context, userID, boardID int) error {
	b, err := s.store.GetBoardByID(ctx, boardID)
	if err != nil {
		return err
	}
	if b.UserID != userID {
		return ErrNotFound // 🤫 404 (Not found) statt 403 (Forbidden)
	}
	return nil
}

// 📑 Spalte → ihr Board → Besitzer?
func (s *Server) checkColumn(ctx context.Context, userID, columnID int) error {
	c, err := s.store.GetColumnByID(ctx, columnID)
	if err != nil {
		return err
	}
	return s.checkBoard(ctx, userID, c.BoardID)
}

// 🃏 Karte → ihre Spalte → ihr Board → Besitzer?
func (s *Server) checkCard(ctx context.Context, userID, cardID int) error {
	c, err := s.store.GetCardByID(ctx, cardID)
	if err != nil {
		return err
	}
	return s.checkColumn(ctx, userID, c.ColumnID)
}
