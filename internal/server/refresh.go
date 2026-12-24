package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"time"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
	refreshCookie   = "refresh_token"
)

func hashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generateRefreshToken() (raw string, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, hashRefreshToken(raw), nil
}

func setRefreshCookie(w http.ResponseWriter, raw string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Value:    raw,
		Path:     "/auth",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(refreshTokenTTL),
		MaxAge:   int(refreshTokenTTL.Seconds()),
	})
}

func clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Value:    "",
		Path:     "/auth",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
	})
}

func (s *Server) issueRefreshToken(ctx context.Context, w http.ResponseWriter, userID string) error {
	raw, hash, err := generateRefreshToken()
	if err != nil {
		return err
	}
	id, err := newUUID()
	if err != nil {
		return err
	}

	if _, err := s.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE expires_at < NOW()`); err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4)`,
		id, userID, hash, time.Now().Add(refreshTokenTTL)); err != nil {
		return err
	}

	setRefreshCookie(w, raw)
	return nil
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookie)
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "missing refresh token")
		return
	}

	userID, newRaw, err := s.rotateRefreshToken(r.Context(), cookie.Value)
	if err != nil {
		clearRefreshCookie(w)
		writeError(w, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	}

	token, err := s.createToken(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create token")
		return
	}
	setRefreshCookie(w, newRaw)
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (s *Server) rotateRefreshToken(ctx context.Context, raw string) (string, string, error) {
	hash := hashRefreshToken(raw)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)

	var userID string
	var expiresAt time.Time
	err = tx.QueryRow(ctx,
		`DELETE FROM refresh_tokens WHERE token_hash = $1 RETURNING user_id::text, expires_at`, hash).
		Scan(&userID, &expiresAt)
	if err != nil {
		return "", "", err
	}
	if time.Now().After(expiresAt) {
		if err := tx.Commit(ctx); err != nil {
			return "", "", err
		}
		return "", "", errors.New("refresh token expired")
	}

	newRaw, newHash, err := generateRefreshToken()
	if err != nil {
		return "", "", err
	}
	id, err := newUUID()
	if err != nil {
		return "", "", err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4)`,
		id, userID, newHash, time.Now().Add(refreshTokenTTL)); err != nil {
		return "", "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", "", err
	}
	return userID, newRaw, nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(refreshCookie); err == nil && cookie.Value != "" {
		_, _ = s.db.Exec(r.Context(),
			`DELETE FROM refresh_tokens WHERE token_hash = $1`, hashRefreshToken(cookie.Value))
	}
	clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}
