package main

import (
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/skrambol/todo-server/internal/middleware"
	"github.com/skrambol/todo-server/internal/todo"
	"log"
	"net/http"
)

func main() {
	repo := todo.NewRepository("todos.json")
	service := todo.NewService(repo)
	handler := todo.NewHandler(service)

	if err := middleware.InitAuth("api_keys.txt"); err != nil {
		log.Fatalf("Failed to load API keys: %v", err)
	}

	router := chi.NewRouter()
	router.Use(chiMiddleware.RequestID)
	router.Use(chiMiddleware.Recoverer)
	router.Use(chiMiddleware.Logger)
	router.Use(middleware.AuthMiddleware)
	router.Mount("/api", todo.GetRoutes(handler))

	log.Fatal(http.ListenAndServe(":8081", router))
}
