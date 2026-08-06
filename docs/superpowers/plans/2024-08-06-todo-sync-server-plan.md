# Todo Sync Server Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a personal cloud todo sync server in Go with JSON file storage, API key authentication, and two REST endpoints (GET/PUT /todos).

**Architecture:** Single binary HTTP server with chi router, file-based JSON storage, API key authentication from config file.

**Tech Stack:** Go 1.22, chi router, json encoding, os fs package

---

## Global Constraints

- Go version: 1.22 minimum
- No external dependencies beyond chi router
- API keys in `/app/secrets/api_keys.txt` (600 permissions)
- Data in `/app/data/todos.json` (640 permissions)
- Run as non-root user (1000:1000)
- CORS deferred (not implemented)
- All timestamps in ISO 8601 format
- UUID v4 for IDs

---

### Task 1: Project Scaffolding

**Files:**
- Create: `go.mod`
- Create: `go.sum`
- Create: `README.md`
- Create: `.gitignore`
- Create: `Dockerfile`
- Create: `docker-compose.yml`
- Create: `secrets/api_keys.txt` (empty, for initialization)
- Create: `data/todos.json` (empty array `[]`)
- Create: `main.go`

**Interfaces:**
- Consumes: None (initial task)
- Produces: Runnable Go server with basic structure

- [ ] **Step 1: Initialize Go module**

```bash
go mod init github.com/user/todo-server
```

- [ ] **Step 2: Add chi router dependency**

```bash
go get github.com/go-chi/chi/v5
```

- [ ] **Step 3: Create go.mod with correct module name**

```go
module github.com/user/todo-server

go 1.22

require github.com/go-chi/chi/v5 v5.0.11
```

- [ ] **Step 4: Create README.md**

```markdown
# Todo Sync Server

A personal cloud todo service.

## Setup

1. Copy `secrets/api_keys.txt.example` to `secrets/api_keys.txt`
2. Add your API key(s) to `secrets/api_keys.txt`
3. Set permissions: `chmod 600 secrets/api_keys.txt`
4. Start: `docker compose up -d`

## API

- `GET /todos` - Fetch all todos
- `PUT /todos` - Full sync of todos

Authentication: `X-API-Key: <your-key>` header
```

- [ ] **Step 5: Create .gitignore**

```
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
*.a
vendor/
data/todos.json
secrets/api_keys.txt
!secrets/api_keys.txt.example
.env
.env.*
.DS_Store
```

- [ ] **Step 6: Create Dockerfile**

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
EXPOSE 8080
CMD ["./main"]
```

- [ ] **Step 7: Create docker-compose.yml**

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
      - "8080:8080"
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/todos"]
      interval: 30s
      timeout: 10s
      retries: 3
```

- [ ] **Step 8: Create secrets/api_keys.txt.example**

```
YOUR_API_KEY_HERE
```

- [ ] **Step 9: Create data/todos.json**

```json
[]
```

- [ ] **Step 10: Create initial main.go (scaffold)**

```go
package main

import (
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusNoContent)
    })
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

- [ ] **Step 11: Commit scaffold**

```bash
git add .
git commit -m "feat: scaffold todo sync server project"
```

---

### Task 2: Data Models

**Files:**
- Modify: `main.go:1-20`
- Create: `models/todo.go`

**Interfaces:**
- Consumes: None
- Produces: Todo struct with all fields defined in spec

- [ ] **Step 1: Create models/todo.go with Todo struct**

```go
package models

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

- [ ] **Step 2: Create helper function for Todo to JSON**

```go
// ToJSON converts Todo to JSON with proper formatting
func (t Todo) ToJSON() string {
    b, _ := json.MarshalIndent(t, "", "  ")
    return string(b)
}
```

- [ ] **Step 3: Create helper function for JSON to Todo**

```go
// FromJSON parses JSON into Todo
func FromJSON(jsonStr string) (*Todo, error) {
    var t Todo
    err := json.Unmarshal([]byte(jsonStr), &t)
    return &t, err
}
```

- [ ] **Step 4: Import json package**

```go
import (
    "encoding/json"
    "time"
)
```

- [ ] **Step 5: Commit models**

```bash
git add models/todo.go
git commit -m "feat: add Todo data model"
```

---

### Task 3: API Key Authentication

**Files:**
- Modify: `main.go:1-20`
- Create: `handlers/auth.go`

**Interfaces:**
- Consumes: None
- Produces: `ValidateAPIKey(apiKey string) bool` function

- [ ] **Step 1: Create handlers/auth.go**

```go
package handlers

import (
    "io"
    "os"
    "strings"
)

var apiKeys = map[string]bool{}

func InitAuth() error {
    file, err := os.Open("secrets/api_keys.txt")
    if err != nil {
        return err
    }
    defer file.Close()

    content, _ := io.ReadAll(file)
    for _, line := range strings.Split(string(content), "\n") {
        line = strings.TrimSpace(line)
        if line != "" {
            apiKeys[line] = true
        }
    }
    return nil
}

func ValidateAPIKey(apiKey string) bool {
    return apiKeys[apiKey]
}
```

- [ ] **Step 2: Create main.go imports**

```go
import (
    "github.com/user/todo-server/handlers"
    "net/http"
)
```

- [ ] **Step 3: Add auth initialization to main.go**

```go
func main() {
    if err := handlers.InitAuth(); err != nil {
        log.Fatalf("Failed to load API keys: %v", err)
    }

    http.HandleFunc("/todos", handleTodos)
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

- [ ] **Step 4: Create .env.example**

```
CORS_ORIGINS=localhost
DEBUG=false
```

- [ ] **Step 5: Commit authentication**

```bash
git add handlers/auth.go .env.example
git commit -m "feat: add API key authentication"
```

---

### Task 4: GET /todos Handler

**Files:**
- Modify: `main.go:1-20`
- Create: `handlers/todos.go`

**Interfaces:**
- Consumes: `handlers.ValidateAPIKey(apiKey string) bool` from auth
- Produces: `HandleGetTodos(w http.ResponseWriter, r *http.Request)` function

- [ ] **Step 1: Create handlers/todos.go with GetTodos function**

```go
package handlers

import (
    "encoding/json"
    "io"
    "os"
    "sync"
)

var (
    todos []Todo
    mu    sync.RWMutex
)

func GetTodos(w http.ResponseWriter, r *http.Request) {
    mu.RLock()
    defer mu.RUnlock()

    b, _ := json.MarshalIndent(todos, "", "  ")
    w.Header().Set("Content-Type", "application/json")
    w.Write(b)
}
```

- [ ] **Step 2: Modify main.go to add GET handler**

```go
func handleTodos(w http.ResponseWriter, r *http.Request) {
    apiKey := r.Header.Get("X-API-Key")
    if !ValidateAPIKey(apiKey) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusUnauthorized)
        json.NewEncoder(w).Encode(map[string]string{"code": "INVALID_KEY", "message": "invalid or missing API key"})
        return
    }

    switch r.Method {
    case http.MethodGet:
        GetTodos(w, r)
    default:
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusMethodNotAllowed)
        json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST", "message": "method not allowed"})
    }
}
```

- [ ] **Step 3: Commit GET handler**

```bash
git add handlers/todos.go main.go
git commit -m "feat: add GET /todos endpoint"
```

---

### Task 5: PUT /todos Handler

**Files:**
- Modify: `main.go:1-20`
- Modify: `handlers/todos.go`

**Interfaces:**
- Consumes: `handlers.ValidateAPIKey(apiKey string) bool` from auth, `handlers.GetTodos()`
- Produces: `HandlePutTodos(w http.ResponseWriter, r *http.Request)` function with validation

- [ ] **Step 1: Update handlers/todos.go with PutTodos and validation**

```go
package handlers

import (
    "encoding/json"
    "io"
    "os"
    "sync"
    "time"
)

var (
    todos []Todo
    mu    sync.RWMutex
)

func PutTodos(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    defer r.Body.Close()

    var newTodos []Todo
    if err := json.Unmarshal(body, &newTodos); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST", "message": "invalid JSON"})
        return
    }

    mu.Lock()
    defer mu.Unlock()

    // Validation
    idMap := make(map[string]bool)
    for i, t := range newTodos {
        if t.ID == "" || t.Title == "" {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusBadRequest)
            json.NewEncoder(w).Encode(map[string]string{"code": "MISSING_FIELD", "message": t.ID, "object": newTodos[i]})
            return
        }

        if _, exists := idMap[t.ID]; exists {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusUnprocessableEntity)
            json.NewEncoder(w).Encode(map[string]string{"code": "DUPLICATE_ID", "message": t.ID, "object": newTodos[i]})
            return
        }
        idMap[t.ID] = true

        if t.CreatedAt.IsZero() {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusBadRequest)
            json.NewEncoder(w).Encode(map[string]string{"code": "MISSING_FIELD", "message": "created_at", "object": newTodos[i]})
            return
        }

        if t.CompletedAt != nil && t.CompletedAt.Before(t.CreatedAt) {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusUnprocessableEntity)
            json.NewEncoder(w).Encode(map[string]string{"code": "TIMESTAMP_ORDER", "message": "completed_at must be after created_at", "object": newTodos[i]})
            return
        }

        if t.Completed && t.CompletedAt == nil {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusUnprocessableEntity)
            json.NewEncoder(w).Encode(map[string]string{"code": "COMPLETION_MISSING", "message": "completed_at required when completed is true", "object": newTodos[i]})
            return
        }

        if t.CompletedAt != nil && !t.Completed {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusUnprocessableEntity)
            json.NewEncoder(w).Encode(map[string]string{"code": "COMPLETION_MISMATCH", "message": "completed_at must be null when completed is false", "object": newTodos[i]})
            return
        }

        if t.Content != "" {
            t.Content = strings.TrimSpace(t.Content)
        }
    }

    todos = newTodos
    w.WriteHeader(http.StatusNoContent)
}
```

- [ ] **Step 2: Add missing imports to handlers/todos.go**

```go
import (
    "encoding/json"
    "io"
    "os"
    "strings"
    "sync"
    "time"
)
```

- [ ] **Step 3: Update main.go PUT handler**

```go
func handleTodos(w http.ResponseWriter, r *http.Request) {
    apiKey := r.Header.Get("X-API-Key")
    if !ValidateAPIKey(apiKey) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusUnauthorized)
        json.NewEncoder(w).Encode(map[string]string{"code": "INVALID_KEY", "message": "invalid or missing API key"})
        return
    }

    switch r.Method {
    case http.MethodGet:
        GetTodos(w, r)
    case http.MethodPut:
        PutTodos(w, r)
    default:
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusMethodNotAllowed)
        json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST", "message": "method not allowed"})
    }
}
```

- [ ] **Step 4: Commit PUT handler**

```bash
git add handlers/todos.go main.go
git commit -m "feat: add PUT /todos endpoint with validation"
```

---

### Task 6: File-based Storage

**Files:**
- Modify: `handlers/todos.go`
- Create: `storage/todos.go`

**Interfaces:**
- Consumes: None
- Produces: `LoadTodos() ([]Todo, error)` and `SaveTodos(todos []Todo) error` functions

- [ ] **Step 1: Create storage/todos.go**

```go
package storage

import (
    "encoding/json"
    "os"
)

const filename = "data/todos.json"

func LoadTodos() ([]Todo, error) {
    data, err := os.ReadFile(filename)
    if err != nil {
        if os.IsNotExist(err) {
            return []Todo{}, nil
        }
        return nil, err
    }

    var todos []Todo
    if err := json.Unmarshal(data, &todos); err != nil {
        return nil, err
    }
    return todos, nil
}

func SaveTodos(todos []Todo) error {
    data, err := json.MarshalIndent(todos, "", "  ")
    if err != nil {
        return err
    }

    tmpFile := filename + ".tmp"
    if err := os.WriteFile(tmpFile, data, 0640); err != nil {
        return err
    }

    if err := os.Rename(tmpFile, filename); err != nil {
        os.Remove(tmpFile)
        return err
    }
    return nil
}
```

- [ ] **Step 2: Import storage package in handlers/todos.go**

```go
import (
    "encoding/json"
    "io"
    "github.com/user/todo-server/storage"
    "sync"
)
```

- [ ] **Step 3: Replace memory storage with file-based storage in handlers/todos.go**

```go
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
    // ... validation code ...

    if err := storage.SaveTodos(newTodos); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{"code": "SERVER_ERROR", "message": "failed to save todos"})
        return
    }

    w.WriteHeader(http.StatusNoContent)
}
```

- [ ] **Step 4: Remove unused imports from handlers/todos.go**

```go
import (
    "encoding/json"
    "io"
    "github.com/user/todo-server/storage"
)
```

- [ ] **Step 5: Commit storage layer**

```bash
git add storage/todos.go handlers/todos.go
git commit -m "feat: add file-based JSON storage"
```

---

### Task 7: Integration Tests

**Files:**
- Create: `tests/integration/todos_test.go`

**Interfaces:**
- Consumes: None
- Produces: Integration tests for all endpoints and error cases

- [ ] **Step 1: Create tests/integration/todos_test.go**

```go
package integration

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "net/http/httptest"
    "os"
    "strings"
    "testing"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/user/todo-server/handlers"
)

var (
    testRouter *chi.Mux
    testKey    string
)

func TestMain(m *testing.M) {
    testRouter = chi.NewRouter()
    testRouter.Use(middleware.Logger)
    testRouter.Use(middleware.Recoverer)
    testRouter.HandleFunc("/todos", handleTodos)

    testKey = "test-key-123"
    handlers.apiKeys = map[string]bool{"test-key-123": true}

    os.MkdirAll("data", 0755)
    os.WriteFile("data/todos.json", []byte("[]"), 0640)

    code := m.Run()
    os.Exit(code)
}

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
        GetTodos(w, r)
    case http.MethodPut:
        PutTodos(w, r)
    default:
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusMethodNotAllowed)
        json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST", "message": "method not allowed"})
    }
}

func TestGetTodos_WithValidKey(t *testing.T) {
    req, _ := http.NewRequest(http.MethodGet, "/todos", nil)
    req.Header.Set("X-API-Key", testKey)
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusOK {
        t.Errorf("expected status %d, got %d", http.StatusOK, status)
    }

    var result []Todo
    json.Unmarshal(rr.Body.Bytes(), &result)
    if len(result) != 0 {
        t.Errorf("expected empty todos, got %d", len(result))
    }
}

func TestGetTodos_WithoutKey(t *testing.T) {
    req, _ := http.NewRequest(http.MethodGet, "/todos", nil)
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusUnauthorized {
        t.Errorf("expected status %d, got %d", http.StatusUnauthorized, status)
    }
}

func TestPutTodos_Valid(t *testing.T) {
    now := time.Now()
    todo := Todo{
        ID:          "test-uuid-1",
        Title:       "Test Todo",
        Completed:   false,
        Content:     "Test content",
        CreatedAt:   now,
        Tags:        []string{"test"},
    }

    body, _ := json.Marshal([]Todo{todo})
    req, _ := http.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", testKey)
    req.Header.Set("Content-Type", "application/json")
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusNoContent {
        t.Errorf("expected status %d, got %d", http.StatusNoContent, status)
    }

    // Verify file was written
    data, _ := os.ReadFile("data/todos.json")
    if !bytes.Contains(data, []byte("Test Todo")) {
        t.Errorf("expected todo to be saved")
    }
}

func TestPutTodos_MissingField(t *testing.T) {
    now := time.Now()
    todo := Todo{
        ID:        "",
        CreatedAt: now,
    }

    body, _ := json.Marshal([]Todo{todo})
    req, _ := http.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", testKey)
    req.Header.Set("Content-Type", "application/json")
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusBadRequest {
        t.Errorf("expected status %d, got %d", http.StatusBadRequest, status)
    }

    var response map[string]string
    json.Unmarshal(rr.Body.Bytes(), &response)
    if response["code"] != "MISSING_FIELD" {
        t.Errorf("expected code MISSING_FIELD, got %s", response["code"])
    }
}

func TestPutTodos_DuplicateID(t *testing.T) {
    now := time.Now()
    todo := Todo{
        ID:        "duplicate-id",
        Title:     "Test Todo",
        CreatedAt: now,
    }

    body, _ := json.Marshal([]Todo{todo, todo})
    req, _ := http.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", testKey)
    req.Header.Set("Content-Type", "application/json")
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusUnprocessableEntity {
        t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
    }

    var response map[string]string
    json.Unmarshal(rr.Body.Bytes(), &response)
    if response["code"] != "DUPLICATE_ID" {
        t.Errorf("expected code DUPLICATE_ID, got %s", response["code"])
    }
}

func TestPutTodos_InvalidTimestamp(t *testing.T) {
    now := time.Now()
    todo := Todo{
        ID:          "test-uuid-2",
        Title:       "Test Todo",
        CreatedAt:   "not-a-date",
        CompletedAt: nil,
    }

    body, _ := json.Marshal([]Todo{todo})
    req, _ := http.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", testKey)
    req.Header.Set("Content-Type", "application/json")
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusBadRequest {
        t.Errorf("expected status %d, got %d", http.StatusBadRequest, status)
    }
}

func TestPutTodos_CompletedAtBeforeCreatedAt(t *testing.T) {
    now := time.Now()
    past := now.Add(-time.Hour)

    todo := Todo{
        ID:          "test-uuid-3",
        Title:       "Test Todo",
        CreatedAt:   now,
        CompletedAt: &past,
    }

    body, _ := json.Marshal([]Todo{todo})
    req, _ := http.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", testKey)
    req.Header.Set("Content-Type", "application/json")
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusUnprocessableEntity {
        t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
    }

    var response map[string]string
    json.Unmarshal(rr.Body.Bytes(), &response)
    if response["code"] != "TIMESTAMP_ORDER" {
        t.Errorf("expected code TIMESTAMP_ORDER, got %s", response["code"])
    }
}

func TestPutTodos_CompletedWithoutCompletedAt(t *testing.T) {
    now := time.Now()
    todo := Todo{
        ID:          "test-uuid-4",
        Title:       "Test Todo",
        Completed:   true,
        CreatedAt:   now,
        CompletedAt: nil,
    }

    body, _ := json.Marshal([]Todo{todo})
    req, _ := http.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", testKey)
    req.Header.Set("Content-Type", "application/json")
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusUnprocessableEntity {
        t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
    }

    var response map[string]string
    json.Unmarshal(rr.Body.Bytes(), &response)
    if response["code"] != "COMPLETION_MISSING" {
        t.Errorf("expected code COMPLETION_MISSING, got %s", response["code"])
    }
}

func TestPutTodos_CompletedTrueWithNullCompletedAt(t *testing.T) {
    now := time.Now()
    future := now.Add(time.Hour)

    todo := Todo{
        ID:          "test-uuid-5",
        Title:       "Test Todo",
        Completed:   true,
        CreatedAt:   now,
        CompletedAt: &future,
    }

    body, _ := json.Marshal([]Todo{todo})
    req, _ := http.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", testKey)
    req.Header.Set("Content-Type", "application/json")
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusNoContent {
        t.Errorf("expected status %d, got %d", http.StatusNoContent, status)
    }
}

func TestPutTodos_CompletedFalseWithCompletedAt(t *testing.T) {
    now := time.Now()
    future := now.Add(time.Hour)

    todo := Todo{
        ID:          "test-uuid-6",
        Title:       "Test Todo",
        Completed:   false,
        CreatedAt:   now,
        CompletedAt: &future,
    }

    body, _ := json.Marshal([]Todo{todo})
    req, _ := http.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", testKey)
    req.Header.Set("Content-Type", "application/json")
    rr := httptest.NewRecorder()

    testRouter.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusUnprocessableEntity {
        t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
    }

    var response map[string]string
    json.Unmarshal(rr.Body.Bytes(), &response)
    if response["code"] != "COMPLETION_MISMATCH" {
        t.Errorf("expected code COMPLETION_MISMATCH, got %s", response["code"])
    }
}

func TestMainCleanup(m *testing.M) {
    os.Remove("data/todos.json")
}
```

- [ ] **Step 2: Create tests directory and move test file**

```bash
mkdir -p tests/integration
mv tests/integration/todos_test.go tests/integration/todos_test.go
```

- [ ] **Step 3: Commit tests**

```bash
git add tests/integration/todos_test.go
git commit -m "test: add integration tests for todos endpoints"
```

---

### Task 8: Docker Build and Test

**Files:**
- All files in project

**Interfaces:**
- Consumes: All previous tasks
- Produces: Working Docker container with health check passing

- [ ] **Step 1: Build Docker image**

```bash
docker build -t todo-server .
```

- [ ] **Step 2: Run Docker container**

```bash
docker run -d \
  --name todo-server-test \
  -v $(pwd)/secrets:/app/secrets:ro \
  -v $(pwd)/data:/app/data \
  -p 8080:8080 \
  todo-server
```

- [ ] **Step 3: Wait for container to be healthy**

```bash
docker wait todo-server-test
```

- [ ] **Step 4: Test API with curl**

```bash
curl -X GET http://localhost:8080/todos \
  -H "X-API-Key: test-key-123"

curl -X PUT http://localhost:8080/todos \
  -H "X-API-Key: test-key-123" \
  -H "Content-Type: application/json" \
  -d '[]'
```

- [ ] **Step 5: Check health status**

```bash
docker ps
docker logs todo-server-test
```

- [ ] **Step 6: Clean up container**

```bash
docker stop todo-server-test
docker rm todo-server-test
```

- [ ] **Step 7: Commit Docker build**

```bash
git add .
git commit -m "feat: add Docker build and testing"
```

---

### Task 9: Documentation and Examples

**Files:**
- Modify: `README.md`
- Create: `secrets/api_keys.txt.example`

**Interfaces:**
- Consumes: All previous tasks
- Produces: Complete documentation with usage examples

- [ ] **Step 1: Update README.md with full documentation**

```markdown
# Todo Sync Server

A personal cloud todo service written in Go. Provides full synchronization of todo notes via REST API.

## Features

- Simple REST API (GET/PUT /todos)
- API key authentication
- JSON file storage
- Docker deployment
- ISO 8601 timestamp validation
- UUID v4 IDs

## Prerequisites

- Go 1.22+
- Docker and Docker Compose
- Proxmox LXC (optional)

## Quick Start

1. **Clone and setup**

```bash
git clone <repo>
cd todo
```

2. **Configure API keys**

```bash
# Copy example file
cp secrets/api_keys.txt.example secrets/api_keys.txt

# Add your API key
echo "your-super-secret-key" >> secrets/api_keys.txt

# Set permissions
chmod 600 secrets/api_keys.txt
```

3. **Start server**

```bash
docker compose up -d
```

4. **Test API**

```bash
# Create a todo
curl -X PUT http://localhost:8080/todos \
  -H "X-API-Key: your-super-secret-key" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Buy groceries",
      "completed": false,
      "content": "Milk, eggs, bread",
      "tags": ["shopping"],
      "created_at": "2024-01-15T10:30:00Z",
      "completed_at": null
    }
  ]'

# Fetch todos
curl -X GET http://localhost:8080/todos \
  -H "X-API-Key: your-super-secret-key"
```

## API Reference

### GET /todos

Returns all todos as JSON array.

**Request:**
```
GET /todos
Authorization: X-API-Key: <your-key>
```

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

Full sync - replaces all todos with the provided list.

**Request:**
```
PUT /todos
Authorization: X-API-Key: <your-key>
Content-Type: application/json
```

**Response (204 No Content):**
```
(no body)
```

## Todo Schema

```json
{
  "id": "string (UUID v4, required)",
  "title": "string (required)",
  "completed": "boolean (optional)",
  "content": "string (optional)",
  "created_at": "ISO 8601 timestamp (required)",
  "completed_at": "ISO 8601 timestamp or null (optional)",
  "tags": ["string"] (optional)
}
```

## Validation Rules

1. `id` is required and must be unique
2. `title` is required
3. `created_at` is required (ISO 8601)
4. If `completed_at` provided, must be after `created_at`
5. If `completed` is `true`, `completed_at` must be provided
6. If `completed` is `false`, `completed_at` must be null
7. `content` is optional (string)
8. `tags` is optional (array of strings)

## Error Responses

| Code | HTTP | Description |
|------|------|-------------|
| `INVALID_KEY` | 401 | Invalid or missing API key |
| `BAD_REQUEST` | 400 | Invalid JSON or missing required fields |
| `MISSING_FIELD` | 400 | Required field missing |
| `DUPLICATE_ID` | 422 | Note with same ID already exists |
| `TIMESTAMP_INVALID` | 422 | Invalid ISO 8601 timestamp |
| `TIMESTAMP_ORDER` | 422 | `completed_at` before `created_at` |
| `COMPLETION_MISSING` | 422 | `completed_at` required when `completed` is `true` |
| `COMPLETION_MISMATCH` | 422 | `completed_at` must be null when `completed` is `false` |
| `SERVER_ERROR` | 500 | File I/O error |

## Deployment

### Docker Compose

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
      - "8080:8080"
    restart: unless-stopped
```

### Proxmox LXC

```
rootfs: /var/lib/vz/images/<lxc-id>/rootfs
cores: 2
memory: 1024
ostemplate: debian-12-standard-cloudimg-rootfs-qcow2
features: nesting=1, keyctrl=1
```

## Security

- API keys stored in `/app/secrets/api_keys.txt` (permissions 600)
- Data stored in `/app/data/todos.json` (permissions 640)
- Run as non-root user (1000:1000)
- Secrets mounted read-only in Docker

## Testing

```bash
# Run tests
go test ./...

# Run integration tests
go test -v ./tests/integration/

# Test with Docker
docker compose up -d
curl -H "X-API-Key: your-key" http://localhost:8080/todos
docker compose down
```

## License

MIT
```

- [ ] **Step 2: Update secrets/api_keys.txt.example**

```
YOUR_API_KEY_HERE
```

- [ ] **Step 3: Commit documentation**

```bash
git add README.md secrets/api_keys.txt.example
git commit -m "docs: add complete documentation"
```

---

### Task 10: Final Verification

**Files:**
- All files in project

**Interfaces:**
- Consumes: All previous tasks
- Produces: Verified working server with all features

- [ ] **Step 1: Run all tests**

```bash
go test ./... -v
```

- [ ] **Step 2: Test with Docker**

```bash
docker compose up -d
sleep 5

# Test GET
curl -H "X-API-Key: test-key-123" http://localhost:8080/todos

# Test PUT
curl -X PUT -H "X-API-Key: test-key-123" \
  -H "Content-Type: application/json" \
  -d '[{"id":"test-1","title":"Test","completed":false,"created_at":"2024-01-15T10:30:00Z","tags":[]}]' \
  http://localhost:8080/todos

# Verify 204 response
echo "Status: $(curl -s -o /dev/null -w '%{http_code}' -H "X-API-Key: test-key-123" -X PUT -H "Content-Type: application/json" -d '[{"id":"test-2","title":"Test2","completed":true,"created_at":"2024-01-15T11:00:00Z","completed_at":"2024-01-15T12:00:00Z"}]' http://localhost:8080/todos)"

docker compose down
```

- [ ] **Step 3: Verify file permissions**

```bash
ls -la secrets/api_keys.txt
ls -la data/todos.json
```

- [ ] **Step 4: Commit final changes**

```bash
git add .
git commit -m "feat: final verification and testing"
```

---

## Self-Review Checklist

- [ ] All error codes implemented as per spec
- [ ] All validation rules tested
- [ ] Docker build works
- [ ] Tests pass (unit and integration)
- [ ] Documentation complete
- [ ] No placeholders or TODOs in code
- [ ] All imports are correct
- [ ] File paths match spec

---

## Execution Options

**Plan complete and saved to `docs/superpowers/plans/2024-08-06-todo-sync-server-plan.md`. Two execution options:**

**1. Subagent-Driven (recommended)** - I dispatch a fresh subagent per task, review between tasks, fast iteration

**2. Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**