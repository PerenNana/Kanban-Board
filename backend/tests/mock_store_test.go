package tests

import (
	"context"
	"sort"

	"golang.org/x/crypto/bcrypt"

	"Uebungsprojekt/backend/internal"
)

// Prüft beim Kompilieren, dass der Mock wirklich alle Store-Methoden hat.
var _ internal.Store = (*mockStore)(nil)

// --- Testnutzer ---
//
// Nutzer 1 "test" besitzt Board 1 (mit Spalten 1+2 und Karte 1) und das leere Board 3.
// Nutzer 2 "anna" besitzt Board 2 (mit Spalte 3 und Karte 2).
// So kann jeder Test prüfen, dass man nur an die EIGENEN Daten kommt.
const (
	testUser     = "test"
	testPassword = "password123"
	annaUser     = "anna"
	annaPassword = "geheim123"
)

// bcrypt mit MinCost, damit die Tests schnell bleiben (echter Server: Cost 10).
// Die Hashes werden nur einmal beim Start berechnet.
var (
	testHash = mustHash(testPassword)
	annaHash = mustHash(annaPassword)
)

func mustHash(pw string) string {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost)
	if err != nil {
		panic(err)
	}
	return string(h)
}

// mockStore hält alle Daten einfach im Arbeitsspeicher (Maps statt Tabellen).
type mockStore struct {
	users        map[int]internal.User
	boards       map[int]internal.Board
	columns      map[int]internal.Column
	cards        map[int]internal.Card
	nextUserID   int
	nextBoardID  int
	nextColumnID int
	nextCardID   int

	// failOn: Methodenname → Fehler, den diese Methode zurückgeben soll.
	// So können Tests gezielt Datenbankfehler simulieren.
	failOn map[string]error
}

// fail liefert den eingetragenen Fehler für eine Methode (oder nil).
func (m *mockStore) fail(method string) error {
	return m.failOn[method]
}

// Jeder Test bekommt einen frischen Mock mit denselben Startdaten.
func newMockStore() *mockStore {
	return &mockStore{
		users: map[int]internal.User{
			1: {ID: 1, Username: testUser, PasswordHash: testHash},
			2: {ID: 2, Username: annaUser, PasswordHash: annaHash},
		},
		boards: map[int]internal.Board{
			1: {ID: 1, UserID: 1, Name: "Testboard"},
			2: {ID: 2, UserID: 2, Name: "Annas Board"},
			3: {ID: 3, UserID: 1, Name: "Leeres Board"},
		},
		columns: map[int]internal.Column{
			1: {ID: 1, BoardID: 1, Name: "To Do", Position: 1},
			2: {ID: 2, BoardID: 1, Name: "Done", Position: 2},
			3: {ID: 3, BoardID: 2, Name: "Annas Spalte", Position: 1},
		},
		cards: map[int]internal.Card{
			1: {ID: 1, ColumnID: 1, Title: "Erste Karte", Description: "Beschreibung", Position: 1},
			2: {ID: 2, ColumnID: 3, Title: "Annas Karte", Description: "privat", Position: 1},
		},
		nextUserID:   3,
		nextBoardID:  4,
		nextColumnID: 4,
		nextCardID:   3,
	}
}

// --- Nutzer ---

func (m *mockStore) CreateUser(ctx context.Context, username, passwordHash string) (internal.User, error) {
	if err := m.fail("CreateUser"); err != nil {
		return internal.User{}, err
	}
	u := internal.User{ID: m.nextUserID, Username: username, PasswordHash: passwordHash}
	m.nextUserID++
	m.users[u.ID] = u
	return u, nil
}

func (m *mockStore) UserExists(ctx context.Context, username string) (bool, error) {
	if err := m.fail("UserExists"); err != nil {
		return false, err
	}
	for _, u := range m.users {
		if u.Username == username {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockStore) GetUserByUsername(ctx context.Context, username string) (internal.User, error) {
	if err := m.fail("GetUserByUsername"); err != nil {
		return internal.User{}, err
	}
	for _, u := range m.users {
		if u.Username == username {
			return u, nil
		}
	}
	return internal.User{}, internal.ErrNotFound
}

func (m *mockStore) GetUserByID(ctx context.Context, id int) (internal.User, error) {
	if err := m.fail("GetUserByID"); err != nil {
		return internal.User{}, err
	}
	u, ok := m.users[id]
	if !ok {
		return internal.User{}, internal.ErrNotFound
	}
	return u, nil
}

// --- Boards ---

func (m *mockStore) ListBoards(ctx context.Context, userID int) ([]internal.Board, error) {
	if err := m.fail("ListBoards"); err != nil {
		return nil, err
	}
	var out []internal.Board
	for _, b := range m.boards {
		if b.UserID == userID {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (m *mockStore) GetBoardByID(ctx context.Context, id int) (internal.Board, error) {
	if err := m.fail("GetBoardByID"); err != nil {
		return internal.Board{}, err
	}
	b, ok := m.boards[id]
	if !ok {
		return internal.Board{}, internal.ErrNotFound
	}
	return b, nil
}

func (m *mockStore) CreateBoard(ctx context.Context, userID int, name string) (internal.Board, error) {
	if err := m.fail("CreateBoard"); err != nil {
		return internal.Board{}, err
	}
	b := internal.Board{ID: m.nextBoardID, UserID: userID, Name: name}
	m.nextBoardID++
	m.boards[b.ID] = b
	return b, nil
}

// Wie in der DB: nur der Name wird geändert, der Besitzer bleibt.
func (m *mockStore) UpdateBoard(ctx context.Context, b internal.Board) error {
	if err := m.fail("UpdateBoard"); err != nil {
		return err
	}
	existing, ok := m.boards[b.ID]
	if !ok {
		return internal.ErrNotFound
	}
	existing.Name = b.Name
	m.boards[b.ID] = existing
	return nil
}

// Wie ON DELETE CASCADE in der DB: Spalten und Karten des Boards verschwinden mit.
func (m *mockStore) DeleteBoard(ctx context.Context, id int) error {
	if err := m.fail("DeleteBoard"); err != nil {
		return err
	}
	if _, ok := m.boards[id]; !ok {
		return internal.ErrNotFound
	}
	delete(m.boards, id)
	for colID, col := range m.columns {
		if col.BoardID == id {
			m.deleteColumnCascade(colID)
		}
	}
	return nil
}

// --- Spalten ---

func (m *mockStore) GetColumnByID(ctx context.Context, id int) (internal.Column, error) {
	if err := m.fail("GetColumnByID"); err != nil {
		return internal.Column{}, err
	}
	c, ok := m.columns[id]
	if !ok {
		return internal.Column{}, internal.ErrNotFound
	}
	return c, nil
}

func (m *mockStore) GetColumnsByBoardID(ctx context.Context, boardID int) ([]internal.Column, error) {
	if err := m.fail("GetColumnsByBoardID"); err != nil {
		return nil, err
	}
	var out []internal.Column
	for _, c := range m.columns {
		if c.BoardID == boardID {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	return out, nil
}

func (m *mockStore) CreateColumn(ctx context.Context, col internal.Column) (internal.Column, error) {
	if err := m.fail("CreateColumn"); err != nil {
		return internal.Column{}, err
	}
	col.ID = m.nextColumnID
	m.nextColumnID++
	m.columns[col.ID] = col
	return col, nil
}

// Wie in der DB: nur Name und Position werden geändert, board_id bleibt.
func (m *mockStore) UpdateColumn(ctx context.Context, c internal.Column) error {
	if err := m.fail("UpdateColumn"); err != nil {
		return err
	}
	existing, ok := m.columns[c.ID]
	if !ok {
		return internal.ErrNotFound
	}
	existing.Name = c.Name
	existing.Position = c.Position
	m.columns[c.ID] = existing
	return nil
}

func (m *mockStore) DeleteColumn(ctx context.Context, id int) error {
	if err := m.fail("DeleteColumn"); err != nil {
		return err
	}
	if _, ok := m.columns[id]; !ok {
		return internal.ErrNotFound
	}
	m.deleteColumnCascade(id)
	return nil
}

// Spalte samt ihrer Karten löschen (wie ON DELETE CASCADE).
func (m *mockStore) deleteColumnCascade(id int) {
	delete(m.columns, id)
	for cardID, card := range m.cards {
		if card.ColumnID == id {
			delete(m.cards, cardID)
		}
	}
}

// --- Karten ---

func (m *mockStore) GetCardByID(ctx context.Context, id int) (internal.Card, error) {
	if err := m.fail("GetCardByID"); err != nil {
		return internal.Card{}, err
	}
	c, ok := m.cards[id]
	if !ok {
		return internal.Card{}, internal.ErrNotFound
	}
	return c, nil
}

func (m *mockStore) GetCardsByColumnID(ctx context.Context, columnID int) ([]internal.Card, error) {
	if err := m.fail("GetCardsByColumnID"); err != nil {
		return nil, err
	}
	var out []internal.Card
	for _, c := range m.cards {
		if c.ColumnID == columnID {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	return out, nil
}

func (m *mockStore) CreateCard(ctx context.Context, c internal.Card) (internal.Card, error) {
	if err := m.fail("CreateCard"); err != nil {
		return internal.Card{}, err
	}
	c.ID = m.nextCardID
	m.nextCardID++
	m.cards[c.ID] = c
	return c, nil
}

func (m *mockStore) UpdateCard(ctx context.Context, c internal.Card) error {
	if err := m.fail("UpdateCard"); err != nil {
		return err
	}
	if _, ok := m.cards[c.ID]; !ok {
		return internal.ErrNotFound
	}
	m.cards[c.ID] = c
	return nil
}

func (m *mockStore) DeleteCard(ctx context.Context, id int) error {
	if err := m.fail("DeleteCard"); err != nil {
		return err
	}
	if _, ok := m.cards[id]; !ok {
		return internal.ErrNotFound
	}
	delete(m.cards, id)
	return nil
}
