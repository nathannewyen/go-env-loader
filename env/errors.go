package env

import "fmt"

// MissingEnvError indicates a required environment variable is not set
type MissingEnvError struct {
	Key string
}

func (e *MissingEnvError) Error() string {
	return fmt.Sprintf("environment variable %s is not set", e.Key)
}

// ParseError indicates a value could not be parsed to the expected type
type ParseError struct {
	Key   string
	Value string
	Type  string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("cannot parse %s=%s as %s", e.Key, e.Value, e.Type)
}

// FileNotFoundError indicates the .env file could not be found
type FileNotFoundError struct {
	Path string
}

func (e *FileNotFoundError) Error() string {
	return fmt.Sprintf("env file not found: %s", e.Path)
}
