package server

import (
	"embed"
	"html/template"
	"io/fs"
	"net/http"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static
var staticFS embed.FS

var templates = template.Must(template.ParseFS(templatesFS, "templates/*.html"))

func (s *Server) homePage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "home.html", map[string]string{"Title": "Todo App"})
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "index.html", map[string]string{"Title": "Todo App"})
}

func (s *Server) adminPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "admin.html", map[string]string{"Title": "Administration"})
}

func renderTemplate(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := templates.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "could not render page", http.StatusInternalServerError)
	}
}

func staticHandler() http.Handler {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(sub))
}
