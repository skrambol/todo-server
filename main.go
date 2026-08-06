package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/user/todo-server/handlers"
)

func handleTodos(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Key")
	if !handlers.ValidateAPIKey(apiKey) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"code": "INVALID_KEY", "message": "invalid or missing API key"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		handlers.GetTodos(w, r)
	case http.MethodPut:
		handlers.PutTodos(w, r)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST", "message": "method not allowed"})
	}
}

func main() {
	if err := handlers.InitAuth(); err != nil {
		log.Fatalf("Failed to load API keys: %v", err)
	}

	http.HandleFunc("/todos", handleTodos)
	log.Fatal(http.ListenAndServe(":8081", nil))
}
