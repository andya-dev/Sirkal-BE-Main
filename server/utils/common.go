package utils

import "os"

func GetEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Helper min function
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
