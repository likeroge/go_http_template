package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/likeroge/hello/internal/models"
	"github.com/likeroge/hello/internal/repos"
	"github.com/likeroge/hello/internal/utils"
)

type NotesHandler struct {
	Repo *repos.NotesRepo
}

func NewNotesHandler(repo *repos.NotesRepo) *NotesHandler {
	return &NotesHandler{
		Repo: repo,
	}
}

func (h *NotesHandler) NotesList(w http.ResponseWriter, r *http.Request) {
	utils.SetContentJSON(w)
	utils.AllowCors(w)
	notes, err := h.Repo.GetAll()
	if err != nil {
		//error to api
		w.Write([]byte(err.Error()))
	}
	encoder := json.NewEncoder(w)
	encoder.Encode(notes)
}

func (h *NotesHandler) Create(w http.ResponseWriter, r *http.Request) {
	utils.SetContentJSON(w)
	utils.AllowCors(w)
	err := r.ParseForm()
	if err != nil {
		w.Write([]byte(err.Error()))
		return
	}
	if r.FormValue("title") == "" || r.FormValue("body") == "" {
		w.Write([]byte(errors.New("Please enter title and body").Error()))
		return
	}

	result, err := h.Repo.Create(&models.CreateNote{
		Title: r.FormValue("title"),
		Text:  r.FormValue("body"),
	})
	if err != nil {
		w.Write([]byte(err.Error()))
		return
	}
	log.Printf("Note %d added", result)
	http.RedirectHandler("/home", http.StatusPermanentRedirect)
}

func (h *NotesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	utils.SetContentJSON(w)
	utils.AllowCors(w)

	deletedId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.NewResponseError(errors.New("wrong id")).ToJSON(w, http.StatusBadRequest)
		return
	}
	result, err := h.Repo.Delete(int64(deletedId))
	switch {
	case errors.Is(sql.ErrNoRows, err):
		utils.NewResponseError(err).ToJSON(w, http.StatusInternalServerError)
	case errors.Is(utils.ErrNotFound, err):
		utils.NewResponseError(err).ToJSON(w, http.StatusNotFound)
	case err != nil:
		utils.NewResponseError(err).ToJSON(w, http.StatusInternalServerError)
	default:
		utils.WriteJSON(w, 200, result)
	}
}

func (h *NotesHandler) FindNoteByID(w http.ResponseWriter, r *http.Request) {
	utils.SetContentJSON(w)
	utils.AllowCors(w)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.NewResponseError(errors.New("wrong id")).ToJSON(w, http.StatusBadRequest)
		return
	}
	result, err := h.Repo.GetNoteByID(int64(id))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		utils.NewResponseError(err).ToJSON(w, http.StatusInternalServerError)
	case err != nil:
		utils.NewResponseError(err).ToJSON(w, http.StatusInternalServerError)
	default:
		utils.WriteJSON(w, 200, result)
	}
}
