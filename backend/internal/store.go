package internal

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("not found")

// Store beschreibt alles, was der Server von einer Datenbank braucht.
type Store interface {

	// Users
	CreateUser(ctx context.Context, username, passwordHash string) (User, error)
	UserExists(ctx context.Context, username string) (bool, error)
	GetUserByUsername(ctx context.Context, username string) (User, error)
	GetUserByID(ctx context.Context, id int) (User, error)

	// Boards - jetzt mit Besitzer (UserID)
	ListBoards(ctx context.Context, userID int) ([]Board, error)
	GetBoardByID(ctx context.Context, id int) (Board, error)
	CreateBoard(ctx context.Context, userID int, name string) (Board, error)
	UpdateBoard(ctx context.Context, b Board) error
	DeleteBoard(ctx context.Context, id int) error

	// Spalten
	GetColumnByID(ctx context.Context, id int) (Column, error)
	GetColumnsByBoardID(ctx context.Context, boardID int) ([]Column, error)
	CreateColumn(ctx context.Context, col Column) (Column, error)
	UpdateColumn(ctx context.Context, c Column) error
	DeleteColumn(ctx context.Context, id int) error

	// Karten
	GetCardByID(ctx context.Context, id int) (Card, error)
	GetCardsByColumnID(ctx context.Context, columnID int) ([]Card, error)
	CreateCard(ctx context.Context, c Card) (Card, error)
	UpdateCard(ctx context.Context, c Card) error
	DeleteCard(ctx context.Context, id int) error
}

// Prüft beim Kompilieren, dass *DB wirklich alle Methoden hat.
var _ Store = (*DB)(nil)
