package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/user/todo-server/handlers"
	"github.com/user/todo-server/models"
	"github.com/user/todo-server/storage"
)

func TestMain(m *testing.M) {
	// Initialize directories
	os.MkdirAll("data", 0755)
	os.MkdirAll("secrets", 0755)
	os.WriteFile("data/todos.json", []byte("[]"), 0640)
	os.WriteFile("secrets/api_keys.txt", []byte("test-key-123\n"), 0600)

	// Initialize auth
	if err := handlers.InitAuth(); err != nil {
		panic(err)
	}

	// Add test key
	handlers.ApiKeys["test-key-123"] = true

	code := m.Run()
	os.Exit(code)
}

func TestPutTodos_Valid(t *testing.T) {
	now := time.Now()
	todo := models.Todo{
		ID:        "test-uuid-1",
		Title:     "Test Todo",
		Completed: false,
		Content:   "Test content",
		CreatedAt: now,
		Tags:      []string{"test"},
	}

	body, _ := json.Marshal([]models.Todo{todo})

	req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
	req.Header.Set("X-API-Key", "test-key-123")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handlers.PutTodos(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, status)
	}

	// Verify file was written
	data, _ := os.ReadFile("data/todos.json")
	if !bytes.Contains(data, []byte("Test Todo")) {
		t.Errorf("expected todo to be saved")
	}
}

func TestPutTodos_MissingField(t *testing.T) {
	now := time.Now()
	todo := models.Todo{
		ID:        "",
		CreatedAt: now,
	}

	body, _ := json.Marshal([]models.Todo{todo})
	req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
	req.Header.Set("X-API-Key", "test-key-123")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handlers.PutTodos(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, status)
	}

	var response map[string]string
	json.Unmarshal(rr.Body.Bytes(), &response)
	if response["code"] != "MISSING_FIELD" {
		t.Errorf("expected code MISSING_FIELD, got %s", response["code"])
	}
}

func TestPutTodos_DuplicateID(t *testing.T) {
	now := time.Now()
	todo := models.Todo{
		ID:        "duplicate-id",
		Title:     "Test Todo",
		CreatedAt: now,
	}

	body, _ := json.Marshal([]models.Todo{todo, todo})
	req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
	req.Header.Set("X-API-Key", "test-key-123")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handlers.PutTodos(rr, req)

	if status := rr.Code; status != http.StatusUnprocessableEntity {
		t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
	}

	var response map[string]string
	json.Unmarshal(rr.Body.Bytes(), &response)
	if response["code"] != "DUPLICATE_ID" {
		t.Errorf("expected code DUPLICATE_ID, got %s", response["code"])
	}
}

func TestPutTodos_CompletedAtBeforeCreatedAt(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Hour)

	todo := models.Todo{
		ID:          "test-uuid-3",
		Title:       "Test Todo",
		CreatedAt:   now,
		CompletedAt: &past,
	}

	body, _ := json.Marshal([]models.Todo{todo})
	req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
	req.Header.Set("X-API-Key", "test-key-123")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handlers.PutTodos(rr, req)

	if status := rr.Code; status != http.StatusUnprocessableEntity {
		t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
	}

	var response map[string]string
	json.Unmarshal(rr.Body.Bytes(), &response)
	if response["code"] != "TIMESTAMP_ORDER" {
		t.Errorf("expected code TIMESTAMP_ORDER, got %s", response["code"])
	}
}

func TestPutTodos_CompletedWithoutCompletedAt(t *testing.T) {
	now := time.Now()
	todo := models.Todo{
		ID:          "test-uuid-4",
		Title:       "Test Todo",
		Completed:   true,
		CreatedAt:   now,
		CompletedAt: nil,
	}

	body, _ := json.Marshal([]models.Todo{todo})
	req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
	req.Header.Set("X-API-Key", "test-key-123")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handlers.PutTodos(rr, req)

	if status := rr.Code; status != http.StatusUnprocessableEntity {
		t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
	}

	var response map[string]string
	json.Unmarshal(rr.Body.Bytes(), &response)
	if response["code"] != "COMPLETION_MISSING" {
		t.Errorf("expected code COMPLETION_MISSING, got %s", response["code"])
	}
}

func TestPutTodos_CompletedTrueWithValidCompletedAt(t *testing.T) {
	now := time.Now()
	future := now.Add(time.Hour)

	todo := models.Todo{
		ID:          "test-uuid-5",
		Title:       "Test Todo",
		Completed:   true,
		CreatedAt:   now,
		CompletedAt: &future,
	}

	body, _ := json.Marshal([]models.Todo{todo})
	req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
	req.Header.Set("X-API-Key", "test-key-123")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handlers.PutTodos(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, status)
	}
}

func TestPutTodos_CompletedFalseWithCompletedAt(t *testing.T) {
	now := time.Now()
	future := now.Add(time.Hour)

	todo := models.Todo{
		ID:          "test-uuid-6",
		Title:       "Test Todo",
		Completed:   false,
		CreatedAt:   now,
		CompletedAt: &future,
	}

	body, _ := json.Marshal([]models.Todo{todo})
	req := httptest.NewRequest(http.MethodPut, "/todos", bytes.NewReader(body))
	req.Header.Set("X-API-Key", "test-key-123")
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handlers.PutTodos(rr, req)

	if status := rr.Code; status != http.StatusUnprocessableEntity {
		t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, status)
	}

	var response map[string]string
	json.Unmarshal(rr.Body.Bytes(), &response)
	if response["code"] != "COMPLETION_MISMATCH" {
		t.Errorf("expected code COMPLETION_MISMATCH, got %s", response["code"])
	}
}

func TestStorage_LoadEmptyFile(t *testing.T) {
	os.WriteFile("data/todos.json", []byte("[]"), 0640)
	todos, err := storage.LoadTodos()
	if err != nil {
		t.Fatalf("Failed to load todos: %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("expected empty todos, got %d", len(todos))
	}
}

func TestStorage_SaveTodos(t *testing.T) {
	todos := []models.Todo{{ID: "1", Title: "Test", CreatedAt: time.Now()}}
	err := storage.SaveTodos(todos)
	if err != nil {
		t.Fatalf("Failed to save todos: %v", err)
	}

	data, err := os.ReadFile("data/todos.json")
	if err != nil {
		t.Fatalf("Failed to read todos: %v", err)
	}

	if !strings.Contains(string(data), "Test") {
		t.Errorf("expected todo to be saved")
	}
}

func TestStorage_AtomicWrite(t *testing.T) {
	// Create a valid file first
	os.WriteFile("data/todos.json", []byte("[]"), 0640)
	todos := []models.Todo{{ID: "1", Title: "Test", CreatedAt: time.Now()}}
	err := storage.SaveTodos(todos)
	if err != nil {
		t.Fatalf("Failed to save: %v", err)
	}

	// Verify file exists and is valid
	data, err := os.ReadFile("data/todos.json")
	if err != nil {
		t.Fatalf("Failed to read: %v", err)
	}

	if !strings.Contains(string(data), "Test") {
		t.Errorf("atomic write failed")
	}
}
