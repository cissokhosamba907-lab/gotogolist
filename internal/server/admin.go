package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type adminUser struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	TodoCount int       `json:"todo_count"`
	CreatedAt time.Time `json:"created_at"`
}

type adminTodo struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	UserEmail   string    `json:"user_email"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.auth(func(w http.ResponseWriter, r *http.Request) {
		var role string
		err := s.db.QueryRow(r.Context(), `SELECT role FROM users WHERE id = $1`, userID(r)).Scan(&role)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid session")
			return
		}
		if role != "admin" {
			writeError(w, http.StatusForbidden, "admin access required")
			return
		}
		next(w, r)
	})
}

func (s *Server) adminListUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(),
		`SELECT u.id::text, u.email, u.role, u.created_at, COUNT(t.id)
		 FROM users u
		 LEFT JOIN todos t ON t.user_id = u.id
		 GROUP BY u.id
		 ORDER BY u.created_at DESC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list users")
		return
	}
	defer rows.Close()

	users := make([]adminUser, 0)
	for rows.Next() {
		var user adminUser
		if err := rows.Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt, &user.TodoCount); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read users")
			return
		}
		users = append(users, user)
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) adminUpdateRole(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if input.Role != "user" && input.Role != "admin" {
		writeError(w, http.StatusBadRequest, "role must be user or admin")
		return
	}

	id := r.PathValue("id")
	if id == userID(r) && input.Role != "admin" {
		writeError(w, http.StatusBadRequest, "you cannot change your own role")
		return
	}

	var updated string
	err := s.db.QueryRow(r.Context(),
		`UPDATE users SET role = $1 WHERE id = $2 RETURNING id::text`, input.Role, id).Scan(&updated)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update role")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": updated, "role": input.Role})
}

func (s *Server) adminDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == userID(r) {
		writeError(w, http.StatusBadRequest, "you cannot delete your own account")
		return
	}

	command, err := s.db.Exec(r.Context(), `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete user")
		return
	}
	if command.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) adminListTodos(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(),
		`SELECT t.id::text, t.user_id::text, u.email, t.title, t.description, t.completed, t.created_at, t.updated_at
		 FROM todos t
		 JOIN users u ON u.id = t.user_id
		 ORDER BY t.created_at DESC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list tasks")
		return
	}
	defer rows.Close()

	todos := make([]adminTodo, 0)
	for rows.Next() {
		var todo adminTodo
		if err := rows.Scan(&todo.ID, &todo.UserID, &todo.UserEmail, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read tasks")
			return
		}
		todos = append(todos, todo)
	}
	writeJSON(w, http.StatusOK, todos)
}

func (s *Server) adminDeleteTodo(w http.ResponseWriter, r *http.Request) {
	command, err := s.db.Exec(r.Context(), `DELETE FROM todos WHERE id = $1`, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete task")
		return
	}
	if command.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
