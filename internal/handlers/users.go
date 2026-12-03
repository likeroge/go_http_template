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

type UsersHandler struct {
	Repo *repos.UsersRepo
}

func NewUsersHandler(repo *repos.UsersRepo) *UsersHandler {
	return &UsersHandler{
		Repo: repo,
	}
}
func (h *UsersHandler) UsersList(w http.ResponseWriter, r *http.Request) {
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

var UserFormValidationErr = errors.New("Please enter correct user name and email")

func (h *UsersHandler) Create(w http.ResponseWriter, r *http.Request) {
	utils.SetContentJSON(w)
	utils.AllowCors(w)
	err := r.ParseForm()
	if err != nil {
		w.Write([]byte(err.Error()))
		return
	}
	name := r.FormValue("username")
	email := r.FormValue("email")

	if name == "" || email == "" {
		w.Write([]byte(UserFormValidationErr.Error()))
		return
	}

	result, err := h.Repo.Create(&models.CreateUser{
		Name:  name,
		Email: email,
	})
	if err != nil {
		utils.NewResponseError(fmt.Errorf("Create User handler err -> %w", err)).ToJSON(w, http.StatusBadRequest)
		return
	}
	log.Printf("User %d added", result)
	http.RedirectHandler("/api/users", http.StatusPermanentRedirect)
}

var ErrWrongUserID = errors.New("Please use correct user ID")

func (h *UsersHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	utils.SetContentJSON(w)
	utils.AllowCors(w)

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.NewResponseError(ErrWrongUserID).ToJSON(w, http.StatusBadRequest)
		return
	}
	result, err := h.Repo.GetUserByID(int64(id))
	switch {
	case errors.Is(err, repos.ErrUserNotFound):
		utils.NewResponseError(err).ToJSON(w, http.StatusNotFound)
	case err != nil:
		utils.NewResponseError(err).ToJSON(w, http.StatusInternalServerError)
	default:
		utils.WriteJSON(w, 200, result)
	}
}
