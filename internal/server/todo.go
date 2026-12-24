package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"example.com/internal/model"
)

func (s *Server) listTodos(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(),
		`SELECT id::text, user_id::text, title, description, completed, created_at, updated_at
		 FROM todos WHERE user_id = $1 ORDER BY created_at DESC`, userID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list tasks")
		return
	}
	defer rows.Close()

	todos := make([]model.Todo, 0)
	for rows.Next() {
		var todo model.Todo
		if err := rows.Scan(&todo.ID, &todo.UserID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read tasks")
			return
		}
		todos = append(todos, todo)
	}
	writeJSON(w, http.StatusOK, todos)
}

func (s *Server) createTodo(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	id, err := newUUID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate task ID")
		return
	}

	var todo model.Todo
	err = s.db.QueryRow(r.Context(),
		`INSERT INTO todos (id, user_id, title, description)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id::text, user_id::text, title, description, completed, created_at, updated_at`,
		id, userID(r), input.Title, input.Description).Scan(&todo.ID, &todo.UserID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create task")
		return
	}
	writeJSON(w, http.StatusCreated, todo)
}

func (s *Server) getTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var todo model.Todo
	err := s.db.QueryRow(r.Context(),
		`SELECT id::text, user_id::text, title, description, completed, created_at, updated_at
		 FROM todos WHERE id = $1 AND user_id = $2`, id, userID(r)).
		Scan(&todo.ID, &todo.UserID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

func (s *Server) updateTodo(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Completed   *bool   `json:"completed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if input.Title != nil {
		trimmed := strings.TrimSpace(*input.Title)
		if trimmed == "" {
			writeError(w, http.StatusBadRequest, "title is required")
			return
		}
		input.Title = &trimmed
	}

	var todo model.Todo
	err := s.db.QueryRow(r.Context(),
		`UPDATE todos SET
		 title = COALESCE($1, title),
		 description = COALESCE($2, description),
		 completed = COALESCE($3, completed),
		 updated_at = NOW()
		 WHERE id = $4 AND user_id = $5
		 RETURNING id::text, user_id::text, title, description, completed, created_at, updated_at`,
		input.Title, input.Description, input.Completed, r.PathValue("id"), userID(r)).
		Scan(&todo.ID, &todo.UserID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

func (s *Server) deleteTodo(w http.ResponseWriter, r *http.Request) {
	command, err := s.db.Exec(r.Context(),
		`DELETE FROM todos WHERE id = $1 AND user_id = $2`, r.PathValue("id"), userID(r))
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
