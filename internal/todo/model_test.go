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
    if len(jsonStr) == 0 {
        t.Errorf("expected JSON to be non-empty")
    }
}

func contains(s, substr string) bool {
    for i := 0; i <= len(s)-len(substr); i++ {
        if s[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}
