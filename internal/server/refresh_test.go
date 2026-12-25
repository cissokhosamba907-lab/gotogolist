package server

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHashRefreshToken(t *testing.T) {
	hash := hashRefreshToken("some-token")
	if len(hash) != 64 {
		t.Errorf("hash length = %d, want 64 hex chars", len(hash))
	}
	if again := hashRefreshToken("some-token"); again != hash {
		t.Errorf("hash not deterministic: %q != %q", again, hash)
	}
	if other := hashRefreshToken("other-token"); other == hash {
		t.Error("different tokens produced the same hash")
	}
}

func TestGenerateRefreshToken(t *testing.T) {
	raw, hash, err := generateRefreshToken()
	if err != nil {
		t.Fatalf("generateRefreshToken() error = %v", err)
	}

	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		t.Fatalf("token is not raw url base64: %v", err)
	}
	if len(decoded) != 32 {
		t.Errorf("decoded token length = %d, want 32 bytes", len(decoded))
	}
	if want := hashRefreshToken(raw); hash != want {
		t.Errorf("hash = %q, want %q", hash, want)
	}

	raw2, _, err := generateRefreshToken()
	if err != nil {
		t.Fatalf("generateRefreshToken() second call error = %v", err)
	}
	if raw2 == raw {
		t.Error("two generated tokens are identical")
	}
}

func TestSetRefreshCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	setRefreshCookie(rec, "raw-token")

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != refreshCookie {
		t.Errorf("Name = %q, want %q", cookie.Name, refreshCookie)
	}
	if cookie.Value != "raw-token" {
		t.Errorf("Value = %q, want raw-token", cookie.Value)
	}
	if !cookie.HttpOnly {
		t.Error("cookie is not HttpOnly")
	}
	if cookie.Path != "/auth" {
		t.Errorf("Path = %q, want /auth", cookie.Path)
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", cookie.SameSite)
	}
	if cookie.MaxAge != int(refreshTokenTTL.Seconds()) {
		t.Errorf("MaxAge = %d, want %d", cookie.MaxAge, int(refreshTokenTTL.Seconds()))
	}
}

func TestClearRefreshCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	clearRefreshCookie(rec)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != refreshCookie {
		t.Errorf("Name = %q, want %q", cookie.Name, refreshCookie)
	}
	if cookie.Value != "" {
		t.Errorf("Value = %q, want empty", cookie.Value)
	}
	if cookie.MaxAge >= 0 {
		t.Errorf("MaxAge = %d, want negative", cookie.MaxAge)
	}
	if !cookie.HttpOnly {
		t.Error("cookie is not HttpOnly")
	}
	if cookie.Path != "/auth" {
		t.Errorf("Path = %q, want /auth", cookie.Path)
	}
}
