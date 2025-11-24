package setbit

import "fmt"

// ErrorCode represents the type of error
type ErrorCode string

const (
	// ErrCodeInvalidConfig indicates invalid client configuration
	ErrCodeInvalidConfig ErrorCode = "invalid_config"
	// ErrCodeAuth indicates authentication failure
	ErrCodeAuth ErrorCode = "auth_error"
	// ErrCodeAPI indicates API error
	ErrCodeAPI ErrorCode = "api_error"
)

// Error represents a SetBit error
type Error struct {
	Code    ErrorCode
	Message string
}

// Error implements the error interface
func (e *Error) Error() string {
	return fmt.Sprintf("setbit: %s: %s", e.Code, e.Message)
}

// Is allows error comparison
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok {
		return false
	}
	return e.Code == t.Code
}
