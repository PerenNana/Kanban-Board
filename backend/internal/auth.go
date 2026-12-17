package internal

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type ctxKey struct{}

const tokenLifetime = 24 * time.Hour

var errInvalidToken = errors.New("ungültiges oder abgelaufenes Token")

// 🧂 Passwort → bcrypt-Hash (Salt wird automatisch erzeugt)
func hashPassword(pw string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost) // Cost 10
	return string(h), err
}

// 🔍 Passt das Passwort zum gespeicherten Hash?
func checkPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// ✍️ Signatur über den Inhalt
func (s *Server) sign(payload string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// 🎫 Token ausstellen: base64("userID:ablauf") + "." + Signatur
func (s *Server) createToken(userID int) string {
	expiry := time.Now().Add(tokenLifetime).Unix()
	payload := fmt.Sprintf("%d:%d", userID, expiry)
	enc := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return enc + "." + s.sign(payload)
}

// 🔎 Token prüfen → userID
func (s *Server) parseToken(token string) (int, error) {
	enc, sig, ok := strings.Cut(token, ".")
	if !ok {
		return 0, errInvalidToken
	}
	raw, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return 0, errInvalidToken
	}
	payload := string(raw)

	// 1. Siegel prüfen 🔏
	if !hmac.Equal([]byte(sig), []byte(s.sign(payload))) {
		return 0, errInvalidToken
	}

	// 2. Inhalt lesen
	idStr, expStr, ok := strings.Cut(payload, ":")
	if !ok {
		return 0, errInvalidToken
	}
	userID, err1 := strconv.Atoi(idStr)
	expiry, err2 := strconv.ParseInt(expStr, 10, 64)
	if err1 != nil || err2 != nil {
		return 0, errInvalidToken
	}

	// 3. Abgelaufen? ⏰
	if time.Now().Unix() > expiry {
		return 0, errInvalidToken
	}
	return userID, nil
}

// 📬 Token aus "Authorization: Bearer <token>" holen
func (s *Server) getUserIDFromAuthToken(r *http.Request) (int, error) {
	header := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || token == "" {
		return 0, errInvalidToken
	}
	return s.parseToken(token)
}

// 🛂 Türsteher: nur mit gültigem Token weiter
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := s.getUserIDFromAuthToken(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "nicht eingeloggt")
			return
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// 🎒 userID im Handler abholen
func userIDFrom(r *http.Request) int {
	id, _ := r.Context().Value(ctxKey{}).(int)
	return id
}
