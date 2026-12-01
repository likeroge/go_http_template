package utils

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

var ErrNotFound = errors.New("Not found")

type ResponseError struct {
	Message string `json:"message"`
}

func NewResponseError(err error) *ResponseError {
	return &ResponseError{
		Message: err.Error(),
	}
}

func (respError *ResponseError) ToJSON(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(respError); err != nil {
		log.Printf("encode response: %v", err) // только лог: исправить уже нельзя
	}
}
