package ollama

import "errors"

// Common errors.
var (
	ErrModelNotFound    = errors.New("model not found")
	ErrDaemonNotRunning = errors.New("ollama daemon not running")
	ErrRequestTimeout   = errors.New("request timed out")
)

// OllamaError is an error from the Ollama API.
type OllamaError struct {
	StatusCode int
	Message    string
}

func (e *OllamaError) Error() string {
	return e.Message
}
