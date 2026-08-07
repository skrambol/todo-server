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
            _, _ = repo.LoadTodos()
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
