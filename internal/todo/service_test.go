package todo

import (
    "os"
    "strings"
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
    if !strings.Contains(err.Error(), "title") {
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


