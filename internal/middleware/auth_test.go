package middleware

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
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
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    path := dir + "/api_keys.txt"
    os.WriteFile(path, []byte("test-key-123\n"), 0600)
    ApiKeys = map[string]bool{}
    
    err = InitAuth(path)
    if err != nil {
        t.Fatalf("failed to init auth: %v", err)
    }
    
    if !ApiKeys["test-key-123"] {
        t.Errorf("expected test-key-123 to be loaded")
    }
}
