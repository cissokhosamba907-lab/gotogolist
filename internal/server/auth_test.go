package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func newTestServer() *Server {
	return &Server{jwtSecret: []byte("test-secret")}
}

func TestCreateToken(t *testing.T) {
	s := newTestServer()

	token, err := s.createToken("user-123")
	if err != nil {
		t.Fatalf("createToken() error = %v", err)
	}

	parsed, err := jwt.ParseWithClaims(token, &jwt.RegisteredClaims{}, func(tok *jwt.Token) (any, error) {
		return s.jwtSecret, nil
	})
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	claims, ok := parsed.Claims.(*jwt.RegisteredClaims)
	if !ok {
		t.Fatal("unexpected claims type")
	}
	if claims.Subject != "user-123" {
		t.Errorf("Subject = %q, want user-123", claims.Subject)
	}
	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		t.Fatal("missing iat/exp claims")
	}
	if got := claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time); got != accessTokenTTL {
		t.Errorf("token TTL = %v, want %v", got, accessTokenTTL)
	}
}

func TestAuthMiddleware(t *testing.T) {
	s := newTestServer()
	token, err := s.createToken("user-123")
	if err != nil {
		t.Fatalf("createToken() error = %v", err)
	}

	handler := s.auth(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(userID(r)))
	})

	req := httptest.NewRequest(http.MethodGet, "/todos", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "user-123" {
		t.Errorf("userID = %q, want user-123", rec.Body.String())
	}
}

func TestAuthMiddlewareRejectsInvalidRequests(t *testing.T) {
	s := newTestServer()

	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "user-123",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
	}).SignedString(s.jwtSecret)
	if err != nil {
		t.Fatalf("sign expired token: %v", err)
	}

	wrongMethod, err := jwt.NewWithClaims(jwt.SigningMethodHS384, jwt.RegisteredClaims{
		Subject:   "user-123",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(s.jwtSecret)
	if err != nil {
		t.Fatalf("sign HS384 token: %v", err)
	}

	wrongSecret, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "user-123",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString([]byte("other-secret"))
	if err != nil {
		t.Fatalf("sign wrong-secret token: %v", err)
	}

	tests := []struct {
		name          string
		authorization string
	}{
		{name: "missing header"},
		{name: "not bearer", authorization: "Basic abc"},
		{name: "bearer without token", authorization: "Bearer"},
		{name: "garbage token", authorization: "Bearer not-a-jwt"},
		{name: "expired token", authorization: "Bearer " + expired},
		{name: "wrong signing method", authorization: "Bearer " + wrongMethod},
		{name: "wrong secret", authorization: "Bearer " + wrongSecret},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler := s.auth(func(w http.ResponseWriter, r *http.Request) {
				t.Error("handler should not be called")
			})

			req := httptest.NewRequest(http.MethodGet, "/todos", nil)
			if tc.authorization != "" {
				req.Header.Set("Authorization", tc.authorization)
			}
			rec := httptest.NewRecorder()
			handler(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}

			var body map[string]string
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body["error"] == "" {
				t.Error("missing error message")
			}
		})
	}
}
