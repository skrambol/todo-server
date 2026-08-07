# Refactor to Layered Architecture Design

**Date:** 2026-08-07

**Author:** User

**Status:** Approved

---

## Overview

Refactor the existing todo sync server to use a proper layered architecture with chi router, separating concerns into distinct layers (handler, service, repository, middleware). This will improve testability, maintainability, and scalability.

### Goals

- Implement layered architecture (handler, service, repository)
- Add chi router for routing
- Separate middleware (auth) into its own package
- Add comprehensive tests for each layer
- Maintain existing functionality and API

### Non-Goals

- Change the API contract
- Add new endpoints
- Add user authentication

---

## Architecture

### Layered Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    HTTP Request                         │
│              (GET /todos, PUT /todos)                   │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────┐
│              Chi Router + Global Middleware             │
│  ┌───────────────────────────────────────────────────┐  │
│  │  router.Use(AuthMiddleware) - Global auth         │  │
│  └───────────────────────────────────────────────────┘  │
│                 ┌──────────────────┐                    │
│                 │ Mount /api       │                    │
│                 └────────┬─────────┘                    │
└──────────────────────────┼─────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│                   Handler Layer                         │
│  todo.Handler {                                         │
│    - GetTodos() - HTTP response handling                │
│    - PutTodos() - Request parsing, validation           │
│    - sendJSON(), sendError() - Response formatting      │
│  }                                                      │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────┐
│                   Service Layer                         │
│  todo.Service {                                         │
│    - GetTodos() - Fetch todos from repository           │
│    - PutTodos() - Business logic, validation            │
│  }                                                      │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────┐
│                  Repository Layer                       │
│  todo.Repository {                                      │
│    - LoadTodos() - Read from file with mutex            │
│    - SaveTodos() - Atomic write to file with mutex      │
│  }                                                      │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────┐
│                   Data Access                           │
│  - data/todos.json (JSON file)                          │
│  - secrets/api_keys.txt (API keys)                      │
└─────────────────────────────────────────────────────────┘
```

---

## File Structure

```
todo-server/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── middleware/
│   │   ├── auth.go              # API key authentication
│   │   └── auth_test.go         # Auth middleware tests
│   └── todo/
│       ├── handler.go           # HTTP handlers
│       ├── handler_test.go      # Handler tests
│       ├── routes.go            # Route definitions
│       ├── service.go           # Business logic
│       ├── service_test.go      # Service tests
│       ├── repository.go        # Data access layer
│       ├── repository_test.go   # Repository tests
│       └── model.go             # Data models
├── tests/
│   └── integration/
│       └── todos_test.go        # End-to-end tests
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── README.md
```

---

## Component Details

### 1. Models Layer (`internal/todo/model.go`)

**Purpose**: Define data structures for todos

```go
package todo

import "time"

type Todo struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Completed   bool      `json:"completed"`
    Content     string    `json:"content,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
    CompletedAt *time.Time `json:"completed_at,omitempty"`
    Tags        []string  `json:"tags,omitempty"`
}
```

**Tests**: `model_test.go` - Test JSON marshaling/unmarshaling

---

### 2. Repository Layer (`internal/todo/repository.go`)

**Purpose**: Data access with file I/O and mutex for concurrent access

```go
package todo

import (
    "encoding/json"
    "os"
    "sync"
)

type Repository struct {
    todos []Todo
    mu    sync.RWMutex
    path  string
}

func NewRepository(path string) *Repository {
    return &Repository{path: path, todos: loadFromFile(path)}
}

func (r *Repository) LoadTodos() ([]Todo, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    return r.todos, nil
}

func (r *Repository) SaveTodos(todos []Todo) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    return saveToFile(r.path, todos)
}
```

**Tests**: `repository_test.go` - Test file I/O, mutex behavior

---

### 3. Service Layer (`internal/todo/service.go`)

**Purpose**: Business logic and validation

```go
package todo

type Service struct {
    repo *Repository
}

func NewService(repo *Repository) *Service {
    return &Service{repo: repo}
}

func (s *Service) GetTodos() ([]Todo, error) {
    return s.repo.LoadTodos()
}

func (s *Service) PutTodos(newTodos []Todo) error {
    // Validation
    for i, t := range newTodos {
        if t.ID == "" || t.Title == "" {
            return errors.New("missing required field: title")
        }
        // ... more validation
    }
    
    return s.repo.SaveTodos(newTodos)
}
```

**Tests**: `service_test.go` - Test validation logic

---

### 4. Handler Layer (`internal/todo/handler.go`)

**Purpose**: HTTP request/response handling

```go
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

func GetTodos(w http.ResponseWriter, r *http.Request) {
    todos, err := service.GetTodos()
    if err != nil {
        sendError(w, http.StatusInternalServerError, "SERVER_ERROR", "failed to load todos")
        return
    }
    sendJSON(w, todos)
}

func PutTodos(w http.ResponseWriter, r *http.Request) {
    var newTodos []Todo
    if err := json.NewDecoder(r.Body).Decode(&newTodos); err != nil {
        sendError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
        return
    }
    
    if err := service.PutTodos(newTodos); err != nil {
        sendError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", err.Error())
        return
    }
    
    w.WriteHeader(http.StatusNoContent)
}

func sendJSON(w http.ResponseWriter, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, code, message string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(map[string]string{"code": code, "message": message})
}
```

**Tests**: `handler_test.go` - Test HTTP response codes

---

### 5. Routes Layer (`internal/todo/routes.go`)

**Purpose**: Define route mappings

```go
package todo

import "github.com/go-chi/chi/v5"

func GetRoutes(handler *Handler) chi.Router {
    r := chi.NewRouter()
    r.Get("/todos", handler.GetTodos)
    r.Put("/todos", handler.PutTodos)
    return r
}
```

**Tests**: `routes_test.go` - Test route configuration (optional)

---

### 6. Middleware Layer (`internal/middleware/auth.go`)

**Purpose**: Global middleware for authentication

```go
package middleware

import (
    "encoding/json"
    "io"
    "net/http"
    "os"
    "strings"
)

var ApiKeys = map[string]bool{}

func InitAuth(path string) error {
    file, err := os.Open(path)
    if err != nil {
        return err
    }
    defer file.Close()

    content, _ := io.ReadAll(file)
    for _, line := range strings.Split(string(content), "\n") {
        line = strings.TrimSpace(line)
        if line != "" {
            ApiKeys[line] = true
        }
    }
    return nil
}

func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        apiKey := r.Header.Get("X-API-Key")
        if !ApiKeys[apiKey] {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusUnauthorized)
            json.NewEncoder(w).Encode(map[string]string{
                "code": "INVALID_KEY",
                "message": "invalid or missing API key",
            })
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

**Tests**: `auth_test.go` - Test auth logic

---

### 7. Main Entry Point (`cmd/server/main.go`)

**Purpose**: Application startup and router setup

```go
package main

import (
    "log"
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/user/todo-server/internal/middleware"
    "github.com/user/todo-server/internal/todo"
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
```

---

## Testing Strategy

### Unit Tests

Test individual components in isolation with fast execution and low dependencies.

| Layer | File | What to Test |
|-------|------|--------------|
| Model | `model_test.go` | JSON marshaling, struct validation |
| Repository | `repository_test.go` | File I/O, mutex locking, atomic writes |
| Service | `service_test.go` | Validation logic, business rules |
| Handler | `handler_test.go` | HTTP response codes, error handling |
| Middleware | `auth_test.go` | Auth validation, key loading |

**Run**: `go test ./internal/...`

### Integration Tests

Test the complete system flow with real HTTP requests.

| Test | File | What to Test |
|------|------|--------------|
| Full CRUD | `tests/integration/todos_test.go` | Create, read, update todos via HTTP |
| Auth | `tests/integration/auth_test.go` | Valid/invalid API key scenarios |
| Error Cases | `tests/integration/errors_test.go` | Invalid inputs, validation errors |

**Run**: `go test ./tests/integration/`

---

## API Contract (Unchanged)

### GET /todos
**Response (200 OK):**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Buy groceries",
    "completed": false,
    "content": "Milk, eggs, bread",
    "created_at": "2024-01-15T10:30:00Z",
    "completed_at": null,
    "tags": ["shopping"]
  }
]
```

### PUT /todos
**Request:**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Buy groceries",
    "completed": false,
    "content": "Milk, eggs, bread",
    "created_at": "2024-01-15T10:30:00Z",
    "completed_at": null,
    "tags": ["shopping"]
  }
]
```

**Response (204 No Content):**
```
(no body)
```

---

## Security

- API keys stored in `/app/secrets/api_keys.txt` with permissions 600
- Data stored in `/app/data/todos.json` with permissions 640
- Run as non-root user (1000:1000)
- Secrets mounted read-only in Docker

---

## Deployment

### Dockerfile
```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /build
COPY . .
RUN go build -o /app/main .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
COPY secrets/api_keys.txt secrets/api_keys.txt
COPY data/todos.json data/todos.json
RUN chown 1000:1000 /app/main /app/secrets /app/data
RUN chmod 600 /app/secrets/api_keys.txt
RUN chmod 640 /app/data/todos.json
USER 1000:1000
EXPOSE 8081
CMD ["./main"]
```

### docker-compose.yml
```yaml
services:
  todo-server:
    build: .
    container_name: todo-server
    user: "1000:1000"
    volumes:
      - ./secrets:/app/secrets:ro
      - ./data:/app/data
    ports:
      - "8080:8081"
    restart: unless-stopped
```

---

## Error Codes

| Code | HTTP | Description |
|------|------|-------------|
| `INVALID_KEY` | 401 | Invalid or missing API key |
| `BAD_REQUEST` | 400 | Invalid JSON or missing required fields |
| `MISSING_FIELD` | 400 | Required field missing |
| `DUPLICATE_ID` | 422 | Note with same ID already exists |
| `TIMESTAMP_ORDER` | 422 | `completed_at` before `created_at` |
| `COMPLETION_MISSING` | 422 | `completed_at` required when `completed` is `true` |
| `COMPLETION_MISMATCH` | 422 | `completed_at` must be null when `completed` is `false` |
| `SERVER_ERROR` | 500 | File I/O error |

---

## Appendix

### ISO 8601 Timestamp Format

Example valid timestamps:
- `2024-01-15T10:30:00Z`
- `2024-01-15T10:30:00+00:00`

### UUID Generation

Use RFC 4122 UUID v4 for IDs. Example in Go:
```go
import "crypto/rand"
import "encoding/hex"

func generateUUID() string {
    uuid := make([]byte, 16)
    _, err := rand.Read(uuid)
    if err != nil {
        panic(err)
    }
    uuid[6] = (uuid[6] & 0x0f) | 0x40
    uuid[8] = (uuid[8] & 0x3f) | 0x80
    return hex.EncodeToString(uuid)
}
```

---

## Approval

This design has been reviewed and approved for implementation.

**Date:** 2026-08-07
**Approved by:** User
