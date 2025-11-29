package env

import (
	"os"
	"strconv"
)

// Get retrieves an environment variable by key
// Returns empty string if not found
func Get(key string) string {
	return os.Getenv(key)
}

// GetRequired retrieves an environment variable and returns an error if not set
func GetRequired(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", &MissingEnvError{Key: key}
	}
	return value, nil
}

// GetInt retrieves an environment variable as an integer
func GetInt(key string) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return 0, &MissingEnvError{Key: key}
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return 0, &ParseError{Key: key, Value: value, Type: "int"}
	}

	return intValue, nil
}

// GetBool retrieves an environment variable as a boolean
func GetBool(key string) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return false, &MissingEnvError{Key: key}
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		return false, &ParseError{Key: key, Value: value, Type: "bool"}
	}

	return boolValue, nil
}

// MustGet retrieves an environment variable or panics if not found
func MustGet(key string) string {
	value, err := GetRequired(key)
	if err != nil {
		panic(err)
	}
	return value
}
