package internal

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Server struct {
	addr   string
	store  Store
	secret []byte
}

// PrepareServer baut den Router und gibt ihn zurück - er lauscht Nicht selbst.
func PrepareServer(addr string, store Store, secret []byte) http.Handler {
	s := &Server{addr: addr, store: store, secret: secret}

	r := chi.NewRouter()

	// 🛂 Middleware: läuft bei JEDER Anfrage
	r.Use(middleware.Logger)                    // Logging
	r.Use(middleware.Recoverer)                 // Fehler statt Crash
	r.Use(middleware.Timeout(30 * time.Second)) // Request-Timeout

	r.Route("/api/v2", func(r chi.Router) {
		// Öffentlich
		r.Post("/auth/register", s.register)
		r.Post("/auth/login", s.login)

		// Nur mit gültigem Token
		r.Group(func(r chi.Router) {
			r.Use(s.requireAuth)

			r.Get("/auth/verify", s.verify)

			// 📑 Spalten (heute)
			r.Get("/column/{boardId}", s.getColumns)
			r.Post("/column/", s.createColumn)
			r.Put("/column/", s.updateColumn)
			r.Delete("/column/", s.deleteColumn)

			// 📋 Boards (nächster Schritt)
			r.Get("/boards", s.listBoards)
			r.Get("/board/{boardId}", s.getBoard)
			r.Post("/board/", s.createBoard)
			r.Put("/board/", s.updateBoard)
			r.Delete("/board/", s.deleteBoard)

			// 🃏 Karten (nächster Schritt)
			r.Get("/card/{columnId}", s.getCards)
			r.Post("/card/", s.createCard)
			r.Put("/card/", s.updateCard)
			r.Delete("/card/", s.deleteCard)
		})
	})

	// Swagger UI
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	return r
}
