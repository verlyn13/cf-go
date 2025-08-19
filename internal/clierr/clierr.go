package clierr

import "fmt"

// Error represents a CLI error with an exit code.
type Error struct {
	Code int
	Err  error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("exit code %d", e.Code)
	}
	return e.Err.Error()
}

func (e *Error) Unwrap() error { return e.Err }

// New creates a new CLI error with the given code and underlying error.
func New(code int, err error) *Error { return &Error{Code: code, Err: err} }
