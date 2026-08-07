package main

import (
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/skrambol/todo-server/internal/middleware"
	"github.com/skrambol/todo-server/internal/todo"
	"log"
	"net/http"
)

// OpenAPI specification
var openapiSpec = `{
  "swagger": "2.0",
  "info": {
    "title": "Todo Sync Server API",
    "description": "A personal cloud todo service with full synchronization via REST API.",
    "version": "1.0.0"
  },
  "host": "localhost:8081",
  "schemes": ["http"],
  "basePath": "/api",
  "paths": {
    "/todos": {
      "get": {
        "summary": "Get all todos",
        "responses": {
          "200": {
            "description": "List of todos",
            "schema": {
              "type": "array",
              "items": {"$ref": "#/definitions/Todo"}
            }
          }
        },
        "operationId": "getTodos"
      },
      "put": {
        "summary": "Update all todos",
        "responses": {
          "204": {"description": "No content"},
          "400": {"description": "Bad Request"},
          "422": {"description": "Validation Error"},
          "500": {"description": "Server Error"}
        },
        "operationId": "putTodos"
      }
    },
    "/openapi.json": {
      "get": {
        "summary": "OpenAPI specification",
        "responses": {
          "200": {"description": "OpenAPI JSON specification"}
        },
        "operationId": "getOpenApi"
      }
    }
  },
  "definitions": {
    "Todo": {
      "type": "object",
      "required": ["id", "title", "created_at"],
      "properties": {
        "id": {"type": "string", "format": "uuid"},
        "title": {"type": "string"},
        "completed": {"type": "boolean"},
        "content": {"type": "string"},
        "created_at": {"type": "string", "format": "date-time"},
        "completed_at": {"type": "string", "format": "date-time"},
        "tags": {"type": "array", "items": {"type": "string"}}
      }
    }
  }
}`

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

	router.Get("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(openapiSpec))
	})

	router.Mount("/api", todo.GetRoutes(handler))

	log.Fatal(http.ListenAndServe(":8081", router))
}
