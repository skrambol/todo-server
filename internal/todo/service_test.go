package todo

import (
    "os"
    "strings"
    "testing"
    "time"
)

func TestService_GetTodos(t *testing.T) {
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    repo := NewRepository(dir + "/todos.json")
    service := NewService(repo)
    
    if todos, err := service.GetTodos(); err != nil {
        t.Fatalf("failed to get todos: %v", err)
    } else {
        if len(todos) != 0 {
            t.Errorf("expected empty todos, got %d", len(todos))
        }
    }
}

func TestService_PutTodos_Validation(t *testing.T) {
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    repo := NewRepository(dir + "/todos.json")
    service := NewService(repo)
    
    if err := service.PutTodos([]Todo{{ID: "1", CreatedAt: time.Now()}}); err == nil {
        t.Errorf("expected error for missing title")
    } else if !strings.Contains(err.Error(), "title") {
        t.Errorf("expected error message to contain 'title', got: %s", err.Error())
    }
}

func TestService_PutTodos_Valid(t *testing.T) {
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    repo := NewRepository(dir + "/todos.json")
    service := NewService(repo)
    
    now := time.Now()
    todos := []Todo{{ID: "1", Title: "Test", Completed: false, CreatedAt: now}}
    if err := service.PutTodos(todos); err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
}
