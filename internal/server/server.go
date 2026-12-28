package server

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	db        *pgxpool.Pool
	jwtSecret []byte
}

func New(db *pgxpool.Pool, jwtSecret string) *Server {
	return &Server{db: db, jwtSecret: []byte(jwtSecret)}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.homePage)
	mux.HandleFunc("GET /app", s.index)
	mux.HandleFunc("GET /admin", s.adminPage)
	mux.Handle("GET /static/", http.StripPrefix("/static/", staticHandler()))
	mux.HandleFunc("POST /signup", s.signup)
	mux.HandleFunc("POST /login", s.login)
	mux.HandleFunc("POST /auth/refresh", s.refresh)
	mux.HandleFunc("POST /auth/logout", s.logout)
	mux.HandleFunc("GET /me", s.auth(s.me))
	mux.HandleFunc("GET /todos", s.auth(s.listTodos))
	mux.HandleFunc("POST /todos", s.auth(s.createTodo))
	mux.HandleFunc("GET /todos/{id}", s.auth(s.getTodo))
	mux.HandleFunc("PUT /todos/{id}", s.auth(s.updateTodo))
	mux.HandleFunc("DELETE /todos/{id}", s.auth(s.deleteTodo))
	mux.HandleFunc("GET /admin/users", s.requireAdmin(s.adminListUsers))
	mux.HandleFunc("PUT /admin/users/{id}/role", s.requireAdmin(s.adminUpdateRole))
	mux.HandleFunc("DELETE /admin/users/{id}", s.requireAdmin(s.adminDeleteUser))
	mux.HandleFunc("GET /admin/todos", s.requireAdmin(s.adminListTodos))
	mux.HandleFunc("DELETE /admin/todos/{id}", s.requireAdmin(s.adminDeleteTodo))
	return mux
}

func newUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b[0:4]) + "-" + hex.EncodeToString(b[4:6]) + "-" + hex.EncodeToString(b[6:8]) + "-" + hex.EncodeToString(b[8:10]) + "-" + hex.EncodeToString(b[10:16]), nil
}
