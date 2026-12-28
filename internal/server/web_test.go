package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebPages(t *testing.T) {
	s := newTestServer()
	handler := s.Handler()

	tests := []struct {
		path     string
		contains []string
	}{
		{path: "/", contains: []string{"Vos tâches, bien organisées.", "Commencer gratuitement", "/app"}},
		{path: "/app", contains: []string{"Todo App", "/static/app.js", "auth-form"}},
		{path: "/admin", contains: []string{"Administration", "/static/admin.js", "Utilisateurs", "Toutes les tâches"}},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
				t.Errorf("Content-Type = %q, want text/html", got)
			}
			body := rec.Body.String()
			for _, want := range tc.contains {
				if !strings.Contains(body, want) {
					t.Errorf("body does not contain %q", want)
				}
			}
		})
	}
}

func TestStaticAssets(t *testing.T) {
	s := newTestServer()
	handler := s.Handler()

	for _, path := range []string{"/static/app.js", "/static/admin.js", "/static/style.css"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if rec.Body.Len() == 0 {
				t.Error("empty body")
			}
		})
	}
}

func TestUnknownRoute(t *testing.T) {
	s := newTestServer()
	handler := s.Handler()

	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}
