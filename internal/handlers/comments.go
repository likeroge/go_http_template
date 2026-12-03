package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/likeroge/hello/internal/models"
	"github.com/likeroge/hello/internal/repos"
	"github.com/likeroge/hello/internal/utils"
)

type CommentsHandler struct {
	Repo *repos.CommentsRepo
}

func NewCommentsHandler(repo *repos.CommentsRepo) *CommentsHandler {
	return &CommentsHandler{
		Repo: repo,
	}
}
func (h *CommentsHandler) UsersList(w http.ResponseWriter, r *http.Request) {
	utils.SetContentJSON(w)
	utils.AllowCors(w)
	entities, err := h.Repo.GetAll()
	if err != nil {
		//error to api
		// w.Write([]byte(err.Error()))
		utils.NewResponseError(fmt.Errorf("UsersList handler err -> %w", err)).ToJSON(w, http.StatusBadRequest)
	}
	encoder := json.NewEncoder(w)
	encoder.Encode(entities)
}

var CommentsFormValidationErr = errors.New("Please enter correct user name and email")

func (h *CommentsHandler) Create(w http.ResponseWriter, r *http.Request) {
	utils.SetContentJSON(w)
	utils.AllowCors(w)
	err := r.ParseForm()
	if err != nil {
		w.Write([]byte(err.Error()))
		return
	}
	text := r.FormValue("text")
	user_id := r.FormValue("user_id")
	note_id := r.FormValue("note_id")

	if text == "" || user_id == "" || note_id == "" {
		w.Write([]byte(UserFormValidationErr.Error()))
		return
	}
	user_id, err = strconv.Atoi(user_id)
	note_id, err = strconv.Atoi(note_id)

	result, err := h.Repo.Create(&models.CreateComment{
		Text:   text,
		UserId: user_id,
		NoteId: note_id,
	})
	if err != nil {
		utils.NewResponseError(fmt.Errorf("Create User handler err -> %w", err)).ToJSON(w, http.StatusBadRequest)
		return
	}
	log.Printf("User %d added", result)
	http.RedirectHandler("/api/users", http.StatusPermanentRedirect)
}
