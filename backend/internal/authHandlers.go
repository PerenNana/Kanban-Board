// Endpukte für register, login, verify und logout
package internal

import (
	"errors"
	"net/http"
	"strings"
)

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// POST /api/v2/auth/register Body: {"username": "...", "password": "..."}
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültiger JSON-Body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 3 || len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest,
			"Benutzername mind. 3 Zeichen, Passwort mind. 8 Zeichen")
		return
	}
	ctx := r.Context()
	exists, err := s.store.UserExists(ctx, req.Username)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "Benutzername ist bereits vergeben")
		return
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "interner Fehler")
		return
	}
	user, err := s.store.CreateUser(ctx, req.Username, hash)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, user) // 🙈 Hash bleibt dank json:"-" draußen
}

// POST /api/v2/auth/login Body: {"username": "...", "password": ""}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültiger JSON-Body")
		return
	}

	user, err := s.store.GetUserByUsername(r.Context(), strings.TrimSpace(req.Username))
	if err != nil && !errors.Is(err, ErrNotFound) {
		writeStoreError(w, err)
		return
	}
	// 🤫 Gleiche Meldung für „Nutzer unbekannt“ und „Passwort falsch“
	if err != nil || !checkPassword(user.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "Benutzername oder Passwort falsch")
		return
	}

	writeJSON(w, http.StatusOK, LoginResponse{
		Token: s.createToken(user.ID),
		User:  user,
	})
}

// GET /api/v2/auth/verify   (Token im Header)
func (s *Server) verify(w http.ResponseWriter, r *http.Request) {
	user, err := s.store.GetUserByID(r.Context(), userIDFarom(r))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Nutzer existiert nicht mehr")
		return
	}
	writeJSON(w, http.StatusOK, user)
}
