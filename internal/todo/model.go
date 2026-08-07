package todo

import "time"

type Todo struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Completed   bool      `json:"completed"`
    Content     string    `json:"content,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
    CompletedAt *time.Time `json:"completed_at,omitempty"`
    Tags        []string  `json:"tags,omitempty"`
}
