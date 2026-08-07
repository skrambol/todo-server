package todo

import "github.com/go-chi/chi/v5"

func GetRoutes(handler *Handler) chi.Router {
    r := chi.NewRouter()
    r.Get("/todos", handler.GetTodos)
    r.Put("/todos", handler.PutTodos)
    return r
}
