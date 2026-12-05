package internal

import "net/http"

type Server struct {
	db Store
}

func NewServer(db Store) *Server {
	return &Server{db: db}
}

// Routen für die API definieren, damit der Server weiß,
// welche Funktion bei welchem Request aufgerufen werden soll.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	const api = "/api/v2"

	// 📋 Boards
	mux.HandleFunc("GET "+api+"/boards", s.listBoards)
	mux.HandleFunc("POST "+api+"/boards", notImplemented) // TODO Etappe B
	mux.HandleFunc("GET "+api+"/boards/{id}", s.getBoard)
	mux.HandleFunc("PUT "+api+"/boards/{id}", notImplemented)    // TODO Etappe B
	mux.HandleFunc("DELETE "+api+"/boards/{id}", notImplemented) // TODO Etappe B

	// 📑 Spalten
	mux.HandleFunc("POST "+api+"/boards/{id}/columns", notImplemented) // TODO Etappe B
	mux.HandleFunc("PUT "+api+"/columns/{id}", notImplemented)         // TODO Etappe B
	mux.HandleFunc("DELETE "+api+"/columns/{id}", notImplemented)      // TODO Etappe B

	// 🃏 Karten
	mux.HandleFunc("POST "+api+"/columns/{id}/cards", s.createCard)
	mux.HandleFunc("GET "+api+"/cards/{id}", s.getCard)
	mux.HandleFunc("PUT "+api+"/cards/{id}", s.updateCard)
	mux.HandleFunc("DELETE "+api+"/cards/{id}", s.deleteCard)

	return mux
}

// Platzhalter für Routen, die noch fehlen
func notImplemented(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "noch nicht implementiert")
}
