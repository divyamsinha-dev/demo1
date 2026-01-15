package errs

import "errors"

// internalError is an unexported struct.
// The outside world cannot see this struct, only the error interface.
type temporaryError struct {
	msg string
}

func (e *temporaryError) Error() string {
	return e.msg
}

// Temporary returns true, indicating this error is transient.
func (e *temporaryError) Temporary() bool {
	return true
}

// NewTemporaryError creates an error that hints a retry is possible.
// This is the "constructor" pattern.
func NewTemporaryError(text string) error {
	return &temporaryError{msg: text}
}

// IsTemporary checks if an error behaves like a temporary error.
// It does NOT check the specific type (Struct), just the behavior (Interface).
func IsTemporary(err error) bool {
	// Define an interface for the behavior we care about
	type temp interface {
		Temporary() bool
	}

	// assertions: can 'err' be treated as 'temp'?
	var te temp
	if errors.As(err, &te) {
		return te.Temporary()
	}
	return false
}
