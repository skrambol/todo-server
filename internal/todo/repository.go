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
    r.todos = todos
    return nil
}

func (r *Repository) SetTodos(todos []Todo) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.todos = todos
}
