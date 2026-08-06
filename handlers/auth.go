package handlers

import (
	"io"
	"os"
	"strings"
)

var ApiKeys = map[string]bool{}

func InitAuth() error {
	file, err := os.Open("secrets/api_keys.txt")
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

func ValidateAPIKey(apiKey string) bool {
	return ApiKeys[apiKey]
}
