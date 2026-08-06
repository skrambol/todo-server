package handlers

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/user/todo-server/models"
	"github.com/user/todo-server/storage"
	"net/http"
)

func GetTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := storage.LoadTodos()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"code": "SERVER_ERROR", "message": "failed to load todos"})
		return
	}

	b, _ := json.MarshalIndent(todos, "", "  ")
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

func PutTodos(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	var newTodos []models.Todo
	if err := json.Unmarshal(body, &newTodos); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST", "message": "invalid JSON"})
		return
	}

	idMap := make(map[string]bool)
	for i, t := range newTodos {
		if t.ID == "" || t.Title == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"code": "MISSING_FIELD", "message": "title"})
			return
		}

		if _, exists := idMap[t.ID]; exists {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			obj, _ := json.Marshal(newTodos[i])
			json.NewEncoder(w).Encode(map[string]string{"code": "DUPLICATE_ID", "message": t.ID, "object": string(obj)})
			return
		}
		idMap[t.ID] = true

		if t.CreatedAt.IsZero() {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"code": "MISSING_FIELD", "message": "created_at"})
			return
		}

		if t.CompletedAt != nil && t.CompletedAt.Before(t.CreatedAt) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			obj, _ := json.Marshal(newTodos[i])
			json.NewEncoder(w).Encode(map[string]string{"code": "TIMESTAMP_ORDER", "message": "completed_at must be after created_at", "object": string(obj)})
			return
		}

		if t.Completed && t.CompletedAt == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			obj, _ := json.Marshal(newTodos[i])
			json.NewEncoder(w).Encode(map[string]string{"code": "COMPLETION_MISSING", "message": "completed_at required when completed is true", "object": string(obj)})
			return
		}

		if t.CompletedAt != nil && !t.Completed {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			obj, _ := json.Marshal(newTodos[i])
			json.NewEncoder(w).Encode(map[string]string{"code": "COMPLETION_MISMATCH", "message": "completed_at must be null when completed is false", "object": string(obj)})
			return
		}

		if t.Content != "" {
			t.Content = strings.TrimSpace(t.Content)
		}
	}

	if err := storage.SaveTodos(newTodos); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"code": "SERVER_ERROR", "message": "failed to save todos"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
