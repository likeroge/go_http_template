package utils

import (
	"encoding/json"
	"log"
	"net/http"
)

func SetContentJSON(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}

func SetContentHTML(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
}

func AllowCors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE, PATCH")
	// w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err) // только лог: исправить уже нельзя
	}
}
