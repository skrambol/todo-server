package todo

import (
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
)

func TestGetRoutes_HasRoutes(t *testing.T) {
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    path := dir + "/todos.json"
    os.WriteFile(path, []byte("[]"), 0640)
    
    service := &Service{repo: NewRepository(path)}
    handler := NewHandler(service)
    
    routes := GetRoutes(handler)
    
    if routes == nil {
        t.Errorf("expected routes to be not nil")
    }
}

func TestGetRoutes_RoutePath(t *testing.T) {
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    path := dir + "/todos.json"
    os.WriteFile(path, []byte("[]"), 0640)
    
    service := &Service{repo: NewRepository(path)}
    handler := NewHandler(service)
    
    routes := GetRoutes(handler)
    
    rr := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/todos", nil)
    
    routes.ServeHTTP(rr, req)
    
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("expected status %d, got %d", http.StatusOK, status)
    }
}
