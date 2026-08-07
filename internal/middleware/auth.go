package middleware

import (
    "encoding/json"
    "io"
    "net/http"
    "os"
    "strings"
)

var ApiKeys = map[string]bool{}

func InitAuth(path string) error {
    file, err := os.Open(path)
    if err != nil {
        return err
    }
    defer file.Close()

    content, _ := io.ReadAll(file)
    for _, line := range strings.Split(string(content), "\n") {
        line = strings.TrimSpace(line)
        if line != "" {
            ApiKeys[line] = true
        }
    }
    return nil
}

func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        apiKey := r.Header.Get("X-API-Key")
        if !ApiKeys[apiKey] {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusUnauthorized)
            json.NewEncoder(w).Encode(map[string]string{"code": "INVALID_KEY", "message": "invalid or missing API key"})
            return
        }
        next.ServeHTTP(w, r)
    })
}
