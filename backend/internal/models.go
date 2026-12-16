package internal

import "fmt"

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	// PasswordHash wird nicht in JSON ausgegeben, daher das `json:"-"` Tag
	PasswordHash string `json:"-"`
}

type Board struct {
	ID     int    `json:"id"`
	UserID int    `json:"user_id"`
	Name   string `json:"name"`
}

type Column struct {
	ID       int    `json:"id"`
	BoardID  int    `json:"board_id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

type Card struct {
	ID          int    `json:"id"`
	ColumnID    int    `json:"column_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Position    int    `json:"position"`
}

// --- Antwort für GET /api/v2/boards/{id} ---
type ColumnView struct {
	Column Column
	Cards  []Card `json:"cards"`
}

type BoardView struct {
	Board   Board
	Columns []ColumnView `json:"columns"`
}

// Daten für card_edit.html
type CardEditView struct {
	Card    Card
	BoardID int `json:"board_id"`
}

// --- Wie soll ein Objekt als Text aussehen? ---

func (b Board) String() string {
	return fmt.Sprintf("Board{ID:%d, Name:%q}", b.ID, b.Name)
}

func (c Column) String() string {
	return fmt.Sprintf("Column{ID:%d, BoardID:%d, Name:%q, Position:%d}",
		c.ID, c.BoardID, c.Name, c.Position)
}

func (c Card) String() string {
	return fmt.Sprintf("Card{ID:%d, ColumnID:%d, Title:%q, Description:%q, Position:%d}",
		c.ID, c.ColumnID, c.Title, c.Description, c.Position)
}
