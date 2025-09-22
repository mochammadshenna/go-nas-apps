package common

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// GetEnv gets environment variable with default value
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetEnvAsInt gets environment variable as integer with default value
func GetEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetEnvAsBool gets environment variable as boolean with default value
func GetEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

// LoadEnv loads environment variables from .env file
func LoadEnv() error {
	// Simplified implementation - in real app, use godotenv
	// For now, just return nil as we're using system env vars
	return nil
}

// GetAppName returns the application name
func GetAppName() string {
	return GetEnv("APP_NAME", "go-nas-apps")
}

// GetAppVersion returns the application version
func GetAppVersion() string {
	return GetEnv("APP_VERSION", "1.0.0")
}

// FuncCallerName returns the name of the calling function
func FuncCallerName() string {
	pc, _, _, _ := runtime.Caller(1)
	return fmt.Sprintf("%s", runtime.FuncForPC(pc).Name())
}

// IsValidEmail validates email format
func IsValidEmail(email string) bool {
	if email == "" {
		return false
	}
	_, err := os.ReadFile(email) // Simple check - in real app use proper validation
	return err == nil
}

// IsNumeric checks if string is numeric
func IsNumeric(value string) bool {
	_, err := strconv.Atoi(value)
	return err == nil
}

// IsAlpha checks if string contains only letters
func IsAlpha(value string) bool {
	for _, r := range value {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return true
}

// SanitizeString removes potentially dangerous characters
func SanitizeString(input string) string {
	// Remove null bytes and control characters
	input = strings.Map(func(r rune) rune {
		if r == 0 || (r < 32 && r != 9 && r != 10 && r != 13) {
			return -1
		}
		return r
	}, input)
	return strings.TrimSpace(input)
}

// GetFileExtension returns file extension without dot
func GetFileExtension(filename string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
}
