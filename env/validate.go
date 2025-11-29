package env

import (
	"os"
)

// RequiredKeys defines a list of environment variables that must be set
type RequiredKeys []string

// Validate checks if all required environment variables are set
// Returns a list of missing keys
func Validate(requiredKeys RequiredKeys) []string {
	missingKeys := []string{}

	for _, key := range requiredKeys {
		if os.Getenv(key) == "" {
			missingKeys = append(missingKeys, key)
		}
	}

	return missingKeys
}

// MustValidate validates required keys and panics if any are missing
func MustValidate(requiredKeys RequiredKeys) {
	missingKeys := Validate(requiredKeys)

	if len(missingKeys) > 0 {
		panic("missing required environment variables: " + formatKeys(missingKeys))
	}
}

// formatKeys joins keys into a comma-separated string
func formatKeys(keys []string) string {
	result := ""
	for i, key := range keys {
		if i > 0 {
			result += ", "
		}
		result += key
	}
	return result
}

// IsSet checks if an environment variable is set (non-empty)
func IsSet(key string) bool {
	return os.Getenv(key) != ""
}
