package handlers

import (
	"html/template"
	"net/http"

	"github.com/likeroge/hello/internal/repos"
	"github.com/likeroge/hello/internal/web"
)

type Handler struct {
	pages        *template.Template
	Repos        *repos.AppRepo
	NotesHandler *NotesHandler
	UsersHandler *UsersHandler
}

func New(p *template.Template, repo *repos.AppRepo) *Handler {
	return &Handler{
		pages:        p,
		Repos:        repo,
		NotesHandler: NewNotesHandler(repo.NotesRepo),
		UsersHandler: NewUsersHandler(repo.UsersRepo),
	}
}

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.FileServerFS(web.Static))
	mux.HandleFunc("GET /home", h.ShowTemplate1)

	mux.HandleFunc("GET /api/notes", h.NotesHandler.NotesList)
	mux.HandleFunc("POST /api/notes", h.NotesHandler.Create)
	mux.HandleFunc("DELETE /api/notes/{id}", h.NotesHandler.Delete)
	mux.HandleFunc("GET /api/notes/{id}", h.NotesHandler.FindNoteByID)

	mux.HandleFunc("GET /api/users", h.UsersHandler.UsersList)
	mux.HandleFunc("POST /api/users", h.UsersHandler.Create)
	mux.HandleFunc("GET /api/users/{id}", h.UsersHandler.GetByID)

	return mux
}

func (h *Handler) ShowTemplate1(w http.ResponseWriter, r *http.Request) {
	h.pages.ExecuteTemplate(w, "index.html", nil)
}
