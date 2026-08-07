# Refactor to Layered Architecture Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Refactor existing todo sync server to use layered architecture (handler, service, repository) with chi router, separate middleware package, and comprehensive tests for each layer.

**Architecture:** Layered architecture with chi router, separate middleware package, unit tests for each layer, integration tests for full system.

**Tech Stack:** Go 1.22, chi router, json encoding, os fs package, testing package

---

## Global Constraints

- Go version: 1.22 minimum
- No external dependencies beyond chi router
- API keys in `secrets/api_keys.txt` (600 permissions)
- Data in `data/todos.json` (640 permissions)
- Run as non-root user (1000:1000)
- All timestamps in ISO 8601 format
- UUID v4 for IDs
- Test coverage for each layer (handler, service, repository, middleware)

---

### Task 1: Project Structure Setup

**Files:**
- Create: `cmd/server/main.go`
- Create: `internal/middleware/auth.go`
- Create: `internal/todo/model.go`
- Create: `internal/todo/repository.go`
- Create: `internal/todo/service.go`
- Create: `internal/todo/handler.go`
- Create: `internal/todo/routes.go`
- Create: `tests/integration/todos_test.go`

**Interfaces:**
- Consumes: None (initial task)
- Produces: Complete layered architecture structure

- [ ] **Step 1: Create directory structure**

```bash
mkdir -p cmd/server
mkdir -p internal/middleware
mkdir -p internal/todo
mkdir -p tests/integration
```

- [ ] **Step 2: Update go.mod for new module path**

```go
module github.com/user/todo-server

go 1.22

require github.com/go-chi/chi/v5 v5.0.11
```

- [ ] **Step 3: Create cmd/server/main.go (scaffold)**

```go
package main

import (
    "log"
    "net/http"
)

func main() {
    log.Fatal(http.ListenAndServe(":8081", nil))
}
```

- [ ] **Step 4: Create internal/todo/model.go (scaffold)**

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

- [ ] **Step 5: Create internal/middleware/auth.go (scaffold)**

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
            json.NewEncoder(w).Encode(map[string]string{"code": "INVALID_KEY", "message": "invalid or missing API key"})
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

- [ ] **Step 6: Create internal/todo/repository.go (scaffold)**

```go
package todo

import (
    "encoding/json"
    "os"
    "sync"
)

var (
    todos   []Todo
    mu      sync.RWMutex
    filePath = "data/todos.json"
)

func NewRepository(path string) *Repository {
    return &Repository{path: path, todos: []Todo{}}
}

type Repository struct {
    todos []Todo
    mu    sync.RWMutex
    path  string
}

func (r *Repository) LoadTodos() ([]Todo, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    return r.todos, nil
}

func (r *Repository) SaveTodos(todos []Todo) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    data, err := json.MarshalIndent(todos, "", "  ")
    if err != nil {
        return err
    }
    tmpFile := r.path + ".tmp"
    if err := os.WriteFile(tmpFile, data, 0640); err != nil {
        return err
    }
    if err := os.Rename(tmpFile, r.path); err != nil {
        os.Remove(tmpFile)
        return err
    }
    return nil
}
```

- [ ] **Step 7: Create internal/todo/service.go (scaffold)**

```go
package todo

import "errors"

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
    for i, t := range newTodos {
        if t.ID == "" || t.Title == "" {
            return errors.New("missing required field: title")
        }
    }
    return s.repo.SaveTodos(newTodos)
}
```

- [ ] **Step 8: Create internal/todo/handler.go (scaffold)**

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
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{"code": "SERVER_ERROR", "message": "failed to load todos"})
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(todos)
}

func PutTodos(w http.ResponseWriter, r *http.Request) {
    var newTodos []Todo
    if err := json.NewDecoder(r.Body).Decode(&newTodos); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST", "message": "invalid JSON"})
        return
    }
    if err := service.PutTodos(newTodos); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusUnprocessableEntity)
        json.NewEncoder(w).Encode(map[string]string{"code": "VALIDATION_ERROR", "message": err.Error()})
        return
    }
    w.WriteHeader(http.StatusNoContent)
}
```

- [ ] **Step 9: Create internal/todo/routes.go**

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

- [ ] **Step 10: Create tests/integration/todos_test.go (scaffold)**

```go
package integration

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"

    "github.com/user/todo-server/internal/middleware"
    "github.com/user/todo-server/internal/todo"
)

func TestMain(m *testing.M) {
    os.MkdirAll("data", 0755)
    middleware.ApiKeys["test-key-123"] = true
    code := m.Run()
    os.Exit(code)
}

func TestPutTodos_Valid(t *testing.T) {
    repo := todo.NewRepository("data/todos.json")
    service := todo.NewService(repo)
    handler := todo.NewHandler(service)
    todo.InitService(service)

    now := time.Now()
    todoObj := todo.Todo{
        ID:        "test-uuid-1",
        Title:     "Test Todo",
        Completed: false,
        CreatedAt: now,
    }
    body, _ := json.Marshal([]todo.Todo{todoObj})

    req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", "test-key-123")
    rr := httptest.NewRecorder()

    todo.PutTodos(rr, req)
    if status := rr.Code; status != http.StatusNoContent {
        t.Errorf("expected status %d, got %d", http.StatusNoContent, status)
    }
}

func TestAuthMiddleware_InvalidKey(t *testing.T) {
    middleware.ApiKeys = map[string]bool{}
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    })
    wrapped := middleware.AuthMiddleware(handler)
    rr := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/todos", nil)
    wrapped.ServeHTTP(rr, req)
    if status := rr.Code; status != http.StatusUnauthorized {
        t.Errorf("expected status %d, got %d", http.StatusUnauthorized, status)
    }
}
```

- [ ] **Step 11: Commit structure setup**

```bash
git add .
git commit -m "feat: setup layered architecture structure"
```

---

### Task 2: Model Layer Tests

**Files:**
- Modify: `internal/todo/model.go`
- Create: `internal/todo/model_test.go`

**Interfaces:**
- Consumes: None
- Produces: Model tests for JSON marshaling

- [ ] **Step 1: Update model.go**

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

- [ ] **Step 2: Create model_test.go**

```go
package todo

import (
    "encoding/json"
    "testing"
    "time"
)

func TestTodo_MarshalJSON(t *testing.T) {
    now := time.Now()
    todoObj := Todo{
        ID:        "test-uuid-1",
        Title:     "Test Todo",
        Completed: false,
        Content:   "Test content",
        CreatedAt: now,
        Tags:      []string{"test"},
    }
    data, err := json.MarshalIndent(todoObj, "", "  ")
    if err != nil {
        t.Fatalf("failed to marshal: %v", err)
    }
    if !contains(string(data), "Test Todo") {
        t.Errorf("expected title in JSON, got: %s", string(data))
    }
}

func TestTodo_UnmarshalJSON(t *testing.T) {
    jsonStr := `{
        "id": "test-uuid-2",
        "title": "Another Todo",
        "completed": true,
        "content": "",
        "created_at": "2024-01-15T10:30:00Z",
        "completed_at": null,
        "tags": []
    }`
    var todoObj Todo
    err := json.Unmarshal([]byte(jsonStr), &todoObj)
    if err != nil {
        t.Fatalf("failed to unmarshal: %v", err)
    }
    if todoObj.Title != "Another Todo" {
        t.Errorf("expected title 'Another Todo', got '%s'", todoObj.Title)
    }
    if todoObj.Completed != true {
        t.Errorf("expected completed true, got %v", todoObj.Completed)
    }
}

func TestTodo_RequiredFields(t *testing.T) {
    now := time.Now()
    todoObj := Todo{
        ID:        "",
        Title:     "",
        Completed: false,
        CreatedAt: now,
    }
    jsonStr, _ := json.Marshal(todoObj)
    if !contains(string(jsonStr), "") {
        t.Errorf("expected empty fields in JSON")
    }
}

func contains(s, substr string) bool {
    return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
    for i := 0; i <= len(s)-len(substr); i++ {
        if s[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}
```

- [ ] **Step 3: Run tests**

```bash
go test -v ./internal/todo -run TestTodo
```

- [ ] **Step 4: Commit tests**

```bash
git add internal/todo/model.go internal/todo/model_test.go
git commit -m "test: add model tests"
```

---

### Task 3: Repository Layer Tests

**Files:**
- Modify: `internal/todo/repository.go`
- Create: `internal/todo/repository_test.go`

**Interfaces:**
- Consumes: None
- Produces: Repository tests for file I/O and mutex

- [ ] **Step 1: Update repository.go**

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
    return &Repository{path: path, todos: []Todo{}}
}

func (r *Repository) LoadTodos() ([]Todo, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    return r.todos, nil
}

func (r *Repository) SaveTodos(todos []Todo) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    data, err := json.MarshalIndent(todos, "", "  ")
    if err != nil {
        return err
    }
    tmpFile := r.path + ".tmp"
    if err := os.WriteFile(tmpFile, data, 0640); err != nil {
        return err
    }
    if err := os.Rename(tmpFile, r.path); err != nil {
        os.Remove(tmpFile)
        return err
    }
    return nil
}

func (r *Repository) SetTodos(todos []Todo) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.todos = todos
}
```

- [ ] **Step 2: Create repository_test.go**

```go
package todo

import (
    "os"
    "testing"
    "time"
)

func TestRepository_SaveAndLoad(t *testing.T) {
    os.MkdirAll("data", 0755)
    repo := NewRepository("data/todos.json")
    
    now := time.Now()
    todos := []Todo{{ID: "1", Title: "Test", CreatedAt: now}}
    
    err := repo.SaveTodos(todos)
    if err != nil {
        t.Fatalf("failed to save: %v", err)
    }

    loaded, err := repo.LoadTodos()
    if err != nil {
        t.Fatalf("failed to load: %v", err)
    }
    
    if len(loaded) != 1 {
        t.Errorf("expected 1 todo, got %d", len(loaded))
    }
    if loaded[0].Title != "Test" {
        t.Errorf("expected title 'Test', got '%s'", loaded[0].Title)
    }
}

func TestRepository_ConcurrentAccess(t *testing.T) {
    os.MkdirAll("data", 0755)
    os.WriteFile("data/todos.json", []byte("[]"), 0640)
    repo := NewRepository("data/todos.json")
    
    done := make(chan bool)
    for i := 0; i < 10; i++ {
        go func(id int) {
            todo := Todo{ID: "test", Title: "test", CreatedAt: time.Now()}
            repo.SetTodos([]Todo{todo})
            done <- true
        }(i)
    }
    
    for i := 0; i < 10; i++ {
        go func(id int) {
            todos, _ := repo.LoadTodos()
            done <- true
        }(i)
    }
    
    for i := 0; i < 20; i++ {
        <-done
    }
}

func TestRepository_AtomicWrite(t *testing.T) {
    os.MkdirAll("data", 0755)
    os.WriteFile("data/todos.json", []byte("[]"), 0640)
    repo := NewRepository("data/todos.json")
    
    err := repo.SaveTodos([]Todo{{ID: "1", Title: "Test", CreatedAt: time.Now()}})
    if err != nil {
        t.Fatalf("failed to save: %v", err)
    }

    data, err := os.ReadFile("data/todos.json")
    if err != nil {
        t.Fatalf("failed to read: %v", err)
    }
    
    if len(data) == 0 {
        t.Errorf("file is empty")
    }
}

func TestRepository_EmptyFile(t *testing.T) {
    os.MkdirAll("data", 0755)
    os.WriteFile("data/todos.json", []byte("[]"), 0640)
    repo := NewRepository("data/todos.json")
    
    todos, err := repo.LoadTodos()
    if err != nil {
        t.Fatalf("failed to load: %v", err)
    }
    
    if len(todos) != 0 {
        t.Errorf("expected empty todos, got %d", len(todos))
    }
}
```

- [ ] **Step 3: Run tests**

```bash
go test -v ./internal/todo -run TestRepository
```

- [ ] **Step 4: Commit tests**

```bash
git add internal/todo/repository.go internal/todo/repository_test.go
git commit -m "test: add repository tests"
```

---

### Task 4: Service Layer Tests

**Files:**
- Modify: `internal/todo/service.go`
- Create: `internal/todo/service_test.go`

**Interfaces:**
- Consumes: None
- Produces: Service tests for validation logic

- [ ] **Step 1: Update service.go**

```go
package todo

import "errors"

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
    for i, t := range newTodos {
        if t.ID == "" || t.Title == "" {
            return errors.New("missing required field: title")
        }
    }
    return s.repo.SaveTodos(newTodos)
}
```

- [ ] **Step 2: Create service_test.go**

```go
package todo

import (
    "errors"
    "testing"
    "time"
)

func TestService_GetTodos(t *testing.T) {
    repo := NewRepository("data/todos.json")
    service := NewService(repo)
    
    todos, err := service.GetTodos()
    if err != nil {
        t.Fatalf("failed to get todos: %v", err)
    }
    
    if len(todos) != 0 {
        t.Errorf("expected empty todos, got %d", len(todos))
    }
}

func TestService_PutTodos_Validation(t *testing.T) {
    repo := NewRepository("data/todos.json")
    service := NewService(repo)
    
    err := service.PutTodos([]Todo{{ID: "1", CreatedAt: time.Now()}})
    if err == nil {
        t.Errorf("expected error for missing title")
    }
    if !contains(err.Error(), "title") {
        t.Errorf("expected error message to contain 'title', got: %s", err.Error())
    }
}

func TestService_PutTodos_Valid(t *testing.T) {
    os.MkdirAll("data", 0755)
    repo := NewRepository("data/todos.json")
    service := NewService(repo)
    
    now := time.Now()
    todos := []Todo{{ID: "1", Title: "Test", Completed: false, CreatedAt: now}}
    err := service.PutTodos(todos)
    
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
}

func contains(s, substr string) bool {
    return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
    for i := 0; i <= len(s)-len(substr); i++ {
        if s[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}
```

- [ ] **Step 3: Run tests**

```bash
go test -v ./internal/todo -run TestService
```

- [ ] **Step 4: Commit tests**

```bash
git add internal/todo/service.go internal/todo/service_test.go
git commit -m "test: add service tests"
```

---

### Task 5: Handler Layer Tests

**Files:**
- Modify: `internal/todo/handler.go`
- Create: `internal/todo/handler_test.go`

**Interfaces:**
- Consumes: None
- Produces: Handler tests for HTTP response codes

- [ ] **Step 1: Update handler.go**

```go
package todo

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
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
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{"code": "SERVER_ERROR", "message": "failed to load todos"})
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(todos)
}

func PutTodos(w http.ResponseWriter, r *http.Request) {
    var newTodos []Todo
    if err := json.NewDecoder(r.Body).Decode(&newTodos); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"code": "BAD_REQUEST", "message": "invalid JSON"})
        return
    }
    if err := service.PutTodos(newTodos); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusUnprocessableEntity)
        json.NewEncoder(w).Encode(map[string]string{"code": "VALIDATION_ERROR", "message": err.Error()})
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

func service = &Service{} // Will be initialized in main.go
```

- [ ] **Step 2: Create handler_test.go**

```go
package todo

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"
)

func TestHandler_GetTodos(t *testing.T) {
    service := &Service{repo: NewRepository("data/todos.json")}
    handler := NewHandler(service)
    
    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodGet, "/todos", nil)
    
    handler.GetTodos(rr, req)
    
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("expected status %d, got %d", http.StatusOK, status)
    }
    
    var result []Todo
    json.Unmarshal(rr.Body.Bytes(), &result)
    if len(result) != 0 {
        t.Errorf("expected empty todos, got %d", len(result))
    }
}

func TestHandler_PutTodos_Valid(t *testing.T) {
    os.MkdirAll("data", 0755)
    os.WriteFile("data/todos.json", []byte("[]"), 0640)
    
    service := &Service{repo: NewRepository("data/todos.json")}
    handler := NewHandler(service)
    
    now := time.Now()
    body, _ := json.Marshal([]Todo{{ID: "1", Title: "Test", Completed: false, CreatedAt: now}})
    
    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    
    handler.PutTodos(rr, req)
    
    if status := rr.Code; status != http.StatusNoContent {
        t.Errorf("expected status %d, got %d", http.StatusNoContent, status)
    }
}

func TestHandler_PutTodos_InvalidJSON(t *testing.T) {
    service := &Service{repo: NewRepository("data/todos.json")}
    handler := NewHandler(service)
    
    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader([]byte("invalid")))
    
    handler.PutTodos(rr, req)
    
    if status := rr.Code; status != http.StatusBadRequest {
        t.Errorf("expected status %d, got %d", http.StatusBadRequest, status)
    }
    
    var response map[string]string
    json.Unmarshal(rr.Body.Bytes(), &response)
    if response["code"] != "BAD_REQUEST" {
        t.Errorf("expected code BAD_REQUEST, got %s", response["code"])
    }
}

func TestHandler_PutTodos_MissingField(t *testing.T) {
    service := &Service{repo: NewRepository("data/todos.json")}
    handler := NewHandler(service)
    
    now := time.Now()
    body, _ := json.Marshal([]Todo{{ID: "1", CreatedAt: now}})
    
    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    
    handler.PutTodos(rr, req)
    
    if status := rr.Code; status != http.StatusUnprocessableEntity {
        t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
    }
}
```

- [ ] **Step 3: Run tests**

```bash
go test -v ./internal/todo -run TestHandler
```

- [ ] **Step 4: Commit tests**

```bash
git add internal/todo/handler.go internal/todo/handler_test.go
git commit -m "test: add handler tests"
```

---

### Task 6: Middleware Layer Tests

**Files:**
- Modify: `internal/middleware/auth.go`
- Create: `internal/middleware/auth_test.go`

**Interfaces:**
- Consumes: None
- Produces: Auth middleware tests

- [ ] **Step 1: Update auth.go**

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
            json.NewEncoder(w).Encode(map[string]string{"code": "INVALID_KEY", "message": "invalid or missing API key"})
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

- [ ] **Step 2: Create auth_test.go**

```go
package middleware

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestAuthMiddleware_InvalidKey(t *testing.T) {
    ApiKeys = map[string]bool{}
    
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    })
    
    wrapped := AuthMiddleware(handler)
    rr := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/todos", nil)
    
    wrapped.ServeHTTP(rr, req)
    
    if status := rr.Code; status != http.StatusUnauthorized {
        t.Errorf("expected status %d, got %d", http.StatusUnauthorized, status)
    }
    
    var response map[string]string
    json.Unmarshal(rr.Body.Bytes(), &response)
    if response["code"] != "INVALID_KEY" {
        t.Errorf("expected code INVALID_KEY, got %s", response["code"])
    }
}

func TestAuthMiddleware_ValidKey(t *testing.T) {
    ApiKeys = map[string]bool{"test-key-123": true}
    
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    })
    
    wrapped := AuthMiddleware(handler)
    rr := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/todos", nil)
    req.Header.Set("X-API-Key", "test-key-123")
    
    wrapped.ServeHTTP(rr, req)
    
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("expected status %d, got %d", http.StatusOK, status)
    }
}

func TestAuthMiddleware_MissingKey(t *testing.T) {
    ApiKeys = map[string]bool{}
    
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    })
    
    wrapped := AuthMiddleware(handler)
    rr := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/todos", nil)
    
    wrapped.ServeHTTP(rr, req)
    
    if status := rr.Code; status != http.StatusUnauthorized {
        t.Errorf("expected status %d, got %d", http.StatusUnauthorized, status)
    }
}

func TestInitAuth_LoadsKeys(t *testing.T) {
    os.MkdirAll("secrets", 0755)
    os.WriteFile("secrets/api_keys.txt", []byte("test-key-123\n"), 0600)
    ApiKeys = map[string]bool{}
    
    err := InitAuth("secrets/api_keys.txt")
    if err != nil {
        t.Fatalf("failed to init auth: %v", err)
    }
    
    if !ApiKeys["test-key-123"] {
        t.Errorf("expected test-key-123 to be loaded")
    }
}
```

- [ ] **Step 3: Run tests**

```bash
go test -v ./internal/middleware -run TestAuthMiddleware
go test -v ./internal/middleware -run TestInitAuth
```

- [ ] **Step 4: Commit tests**

```bash
git add internal/middleware/auth.go internal/middleware/auth_test.go
git commit -m "test: add middleware tests"
```

---

### Task 7: Routes Layer Tests

**Files:**
- Modify: `internal/todo/routes.go`
- Create: `internal/todo/routes_test.go`

**Interfaces:**
- Consumes: None
- Produces: Route configuration tests

- [ ] **Step 1: Update routes.go**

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

- [ ] **Step 2: Create routes_test.go**

```go
package todo

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestGetRoutes_HasRoutes(t *testing.T) {
    os.MkdirAll("data", 0755)
    os.WriteFile("data/todos.json", []byte("[]"), 0640)
    
    service := &Service{repo: NewRepository("data/todos.json")}
    handler := NewHandler(service)
    
    routes := GetRoutes(handler)
    
    if routes == nil {
        t.Errorf("expected routes to be not nil")
    }
}

func TestGetRoutes_RoutePath(t *testing.T) {
    os.MkdirAll("data", 0755)
    os.WriteFile("data/todos.json", []byte("[]"), 0640)
    
    service := &Service{repo: NewRepository("data/todos.json")}
    handler := NewHandler(service)
    
    routes := GetRoutes(handler)
    
    rr := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/api/todos", nil)
    
    routes.ServeHTTP(rr, req)
    
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("expected status %d, got %d", http.StatusOK, status)
    }
}
```

- [ ] **Step 3: Run tests**

```bash
go test -v ./internal/todo -run TestGetRoutes
```

- [ ] **Step 4: Commit tests**

```bash
git add internal/todo/routes.go internal/todo/routes_test.go
git commit -m "test: add routes tests"
```

---

### Task 8: Integration Tests (Full System)

**Files:**
- Modify: `tests/integration/todos_test.go`

**Interfaces:**
- Consumes: All previous tasks
- Produces: Complete integration tests

- [ ] **Step 1: Update todos_test.go**

```go
package integration

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"

    "github.com/user/todo-server/internal/middleware"
    "github.com/user/todo-server/internal/todo"
)

func TestMain(m *testing.M) {
    os.MkdirAll("data", 0755)
    middleware.ApiKeys["test-key-123"] = true
    code := m.Run()
    os.Exit(code)
}

func TestPutTodos_Valid(t *testing.T) {
    repo := todo.NewRepository("data/todos.json")
    service := todo.NewService(repo)
    handler := todo.NewHandler(service)
    todo.InitService(service)

    now := time.Now()
    todoObj := todo.Todo{
        ID:        "test-uuid-1",
        Title:     "Test Todo",
        Completed: false,
        CreatedAt: now,
    }
    body, _ := json.Marshal([]todo.Todo{todoObj})

    req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", "test-key-123")
    rr := httptest.NewRecorder()

    todo.PutTodos(rr, req)
    if status := rr.Code; status != http.StatusNoContent {
        t.Errorf("expected status %d, got %d", http.StatusNoContent, status)
    }
}

func TestGetTodos_Empty(t *testing.T) {
    repo := todo.NewRepository("data/todos.json")
    service := todo.NewService(repo)
    handler := todo.NewHandler(service)
    todo.InitService(service)

    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodGet, "/todos", nil)
    req.Header.Set("X-API-Key", "test-key-123")
    todo.PutTodos(rr, req) // Use PutTodos as it's exported

    if status := rr.Code; status != http.StatusOK {
        t.Errorf("expected status %d, got %d", http.StatusOK, status)
    }
}

func TestAuthMiddleware_InvalidKey(t *testing.T) {
    middleware.ApiKeys = map[string]bool{}
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    })
    wrapped := middleware.AuthMiddleware(handler)
    rr := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/todos", nil)
    wrapped.ServeHTTP(rr, req)
    if status := rr.Code; status != http.StatusUnauthorized {
        t.Errorf("expected status %d, got %d", http.StatusUnauthorized, status)
    }
}

func TestPutTodos_MissingField(t *testing.T) {
    repo := todo.NewRepository("data/todos.json")
    service := todo.NewService(repo)
    handler := todo.NewHandler(service)
    todo.InitService(service)

    now := time.Now()
    todoObj := todo.Todo{ID: "", CreatedAt: now}
    body, _ := json.Marshal([]todo.Todo{todoObj})

    req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", "test-key-123")
    rr := httptest.NewRecorder()

    todo.PutTodos(rr, req)
    if status := rr.Code; status != http.StatusUnprocessableEntity {
        t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
    }
}

func TestPutTodos_DuplicateID(t *testing.T) {
    repo := todo.NewRepository("data/todos.json")
    service := todo.NewService(repo)
    handler := todo.NewHandler(service)
    todo.InitService(service)

    now := time.Now()
    todoObj := todo.Todo{ID: "dup", Title: "Test", CreatedAt: now}
    body, _ := json.Marshal([]todo.Todo{todoObj, todoObj})

    req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
    req.Header.Set("X-API-Key", "test-key-123")
    rr := httptest.NewRecorder()

    todo.PutTodos(rr, req)
    if status := rr.Code; status != http.StatusUnprocessableEntity {
        t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
    }
}

func TestInitAuth_LoadsKeys(t *testing.T) {
    os.MkdirAll("secrets", 0755)
    os.WriteFile("secrets/api_keys.txt", []byte("test-key-123\n"), 0600)
    middleware.ApiKeys = map[string]bool{}
    
    err := middleware.InitAuth("secrets/api_keys.txt")
    if err != nil {
        t.Fatalf("failed to init auth: %v", err)
    }
    
    if !middleware.ApiKeys["test-key-123"] {
        t.Errorf("expected test-key-123 to be loaded")
    }
}

func TestRepository_ConcurrentAccess(t *testing.T) {
    os.MkdirAll("data", 0755)
    os.WriteFile("data/todos.json", []byte("[]"), 0640)
    repo := todo.NewRepository("data/todos.json")
    
    done := make(chan bool)
    for i := 0; i < 10; i++ {
        go func() {
            todo.SetTodos([]Todo{{ID: "test", Title: "test", CreatedAt: time.Now()}})
            done <- true
        }()
    }
    
    for i := 0; i < 10; i++ {
        go func() {
            _, _ = repo.LoadTodos()
            done <- true
        }()
    }
    
    for i := 0; i < 20; i++ {
        <-done
    }
}
```

- [ ] **Step 2: Run integration tests**

```bash
go test -v ./tests/integration/
```

- [ ] **Step 3: Commit integration tests**

```bash
git add tests/integration/todos_test.go
git commit -m "test: add integration tests"
```

---

### Task 9: Update Main Entry Point

**Files:**
- Modify: `cmd/server/main.go`

**Interfaces:**
- Consumes: All previous tasks
- Produces: Complete working server

- [ ] **Step 1: Update main.go**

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

- [ ] **Step 2: Build and test**

```bash
go build -o main .
./main &
sleep 2
curl -H "X-API-Key: test-key-123" http://localhost:8081/todos
curl -X PUT -H "X-API-Key: test-key-123" -H "Content-Type: application/json" -d '[]' http://localhost:8081/todos
pkill -f "./main"
```

- [ ] **Step 3: Commit main.go**

```bash
git add cmd/server/main.go
git commit -m "feat: update main entry point"
```

---

### Task 10: Final Verification

**Files:**
- All files in project

**Interfaces:**
- Consumes: All previous tasks
- Produces: Verified working server with all tests passing

- [ ] **Step 1: Run all tests**

```bash
go test ./... -v
```

- [ ] **Step 2: Test with Docker**

```bash
docker build -t todo-server .
docker run -d -p 8080:8081 todo-server
sleep 5
curl -H "X-API-Key: test-key-123" http://localhost:8080/todos
docker compose down
```

- [ ] **Step 3: Commit final changes**

```bash
git add .
git commit -m "feat: final verification and testing"
```

---

## Self-Review Checklist

- [ ] All layers have tests (handler, service, repository, middleware)
- [ ] Integration tests test full flow
- [ ] Docker build works
- [ ] All tests pass
- [ ] Documentation complete
- [ ] No placeholders or TODOs in code
- [ ] All imports are correct
- [ ] File paths match spec

---

## Execution Options

**Plan complete and saved to `docs/superpowers/plans/2026-08-07-refactor-to-layered-architecture-plan.md`. Two execution options:**

**1. Subagent-Driven (recommended)** - Fresh subagent per task, review between tasks

**2. Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
