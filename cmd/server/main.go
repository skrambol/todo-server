package main

import (
    "log"
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/skrambol/todo-server/internal/middleware"
    "github.com/skrambol/todo-server/internal/todo"
)

func main() {
    repo := todo.NewRepository("data/todos.json")
    service := todo.NewService(repo)
    handler := todo.NewHandler(service)
    
    if err := middleware.InitAuth("secrets/api_keys.txt"); err != nil {
        log.Fatalf("Failed to load API keys: %v", err)
    }
    
    router := chi.NewRouter()
    router.Use(middleware.AuthMiddleware)
    router.Mount("/api", todo.GetRoutes(handler))
    
    log.Fatal(http.ListenAndServe(":8081", router))
}
