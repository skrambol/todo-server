package todo

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"
)

func TestHandler_GetTodos(t *testing.T) {
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    service := &Service{repo: NewRepository(dir + "/todos.json")}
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
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    service := &Service{repo: NewRepository(dir + "/todos.json")}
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
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    service := &Service{repo: NewRepository(dir + "/todos.json")}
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
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    service := &Service{repo: NewRepository(dir + "/todos.json")}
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
