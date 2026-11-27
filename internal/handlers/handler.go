package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/likeroge/hello/internal/repos"
	"github.com/likeroge/hello/internal/web"
)

type Handler struct {
	pages *template.Template
	Repos *repos.AppRepo
}

func New(p *template.Template, repo *repos.AppRepo) *Handler {
	return &Handler{
		pages: p,
		Repos: repo,
	}
}

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.FileServerFS(web.Static))
	mux.HandleFunc("GET /", TestHandler)
	mux.HandleFunc("GET /home", h.ShowTemplate1)
	mux.HandleFunc("GET /notes", h.AllNotes)
	mux.HandleFunc("POST /notes", h.Create)
	return mux
}

func TestHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello"))
}

func (h *Handler) ShowTemplate1(w http.ResponseWriter, r *http.Request) {
	h.pages.ExecuteTemplate(w, "index.html", nil)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.Write([]byte(err.Error()))
	}
	fmt.Println(string(body))

	// decoder := json.NewDecoder(r.Body)
	// var user User
	// decoder.Decode(&user)
	// fmt.Println(user)
}

func (h *Handler) AllNotes(w http.ResponseWriter, r *http.Request) {
	notes, err := h.Repos.NotesRepo.GetAll()
	fmt.Println(notes)
	if err != nil {
		//error to api
		w.Write([]byte(err.Error()))
	}
	// jsonData, err := json.Marshal(notes)
	encoder := json.NewEncoder(w)
	if err != nil {
		//json marshalling error
		w.Write([]byte(err.Error()))
	}
	l := log.New(os.Stdout, "==>", 0)
	l.Println("Json to web")
	encoder.Encode(notes)
	// w.Write(jsonData)
}
