package todo

import (
    "encoding/json"
    "net/http"
)

type Handler struct {
    service *Service
}

func NewHandler(svc *Service) *Handler {
    return &Handler{service: svc}
}

func (h *Handler) GetTodos(w http.ResponseWriter, r *http.Request) {
    todos, err := h.service.GetTodos()
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{"code": "SERVER_ERROR", "message": "failed to load todos"})
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(todos)
}

func (h *Handler) PutTodos(w http.ResponseWriter, r *http.Request) {
    var newTodos []Todo
    if err := json.NewDecoder(r.Body).Decode(&newTodos); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST", "message": "invalid JSON"})
        return
    }
    if err := h.service.PutTodos(newTodos); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusUnprocessableEntity)
        json.NewEncoder(w).Encode(map[string]string{"code": "VALIDATION_ERROR", "message": err.Error()})
        return
    }
    w.WriteHeader(http.StatusNoContent)
}
