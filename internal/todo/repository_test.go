package todo

import (
    "os"
    "testing"
    "time"
)

func TestRepository_SaveAndLoad(t *testing.T) {
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    repo := NewRepository(dir + "/todos.json")
    
    now := time.Now()
    todos := []Todo{{ID: "1", Title: "Test", CreatedAt: now}}
    
    if err := repo.SaveTodos(todos); err != nil {
        t.Fatalf("failed to save: %v", err)
    }

    if loaded, err := repo.LoadTodos(); err != nil {
        t.Fatalf("failed to load: %v", err)
    } else {
        if len(loaded) != 1 {
            t.Errorf("expected 1 todo, got %d", len(loaded))
        }
        if loaded[0].Title != "Test" {
            t.Errorf("expected title 'Test', got '%s'", loaded[0].Title)
        }
    }
}

func TestRepository_ConcurrentAccess(t *testing.T) {
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    path := dir + "/todos.json"
    os.WriteFile(path, []byte("[]"), 0640)
    repo := NewRepository(path)
    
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
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    path := dir + "/todos.json"
    os.WriteFile(path, []byte("[]"), 0640)
    repo := NewRepository(path)
    
    if err := repo.SaveTodos([]Todo{{ID: "1", Title: "Test", CreatedAt: time.Now()}}); err != nil {
        t.Fatalf("failed to save: %v", err)
    }

    data, err := os.ReadFile(path)
    if err != nil {
        t.Fatalf("failed to read: %v", err)
    }
    
    if len(data) == 0 {
        t.Errorf("file is empty")
    }
}

func TestRepository_EmptyFile(t *testing.T) {
    dir, err := os.MkdirTemp(os.TempDir(), "todo-test-*")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(dir)
    
    path := dir + "/todos.json"
    os.WriteFile(path, []byte("[]"), 0640)
    repo := NewRepository(path)
    
    if todos, err := repo.LoadTodos(); err != nil {
        t.Fatalf("failed to load: %v", err)
    } else {
        if len(todos) != 0 {
            t.Errorf("expected empty todos, got %d", len(todos))
        }
    }
}
