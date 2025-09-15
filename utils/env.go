package utils

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func LoadEnv() error {
	return godotenv.Load()
}

// GetEnvAsSlice returns environment variable as a slice of strings split by delimiter
// Trims whitespace from each element and filters out empty strings
func GetEnvAsSlice(key, delimiter string, defaultValue []string) []string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	parts := strings.Split(value, delimiter)
	var result []string
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}

	if len(result) == 0 {
		return defaultValue
	}

	return result
}
