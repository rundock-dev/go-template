// Package apperr is the centralized error type for the application.
//
// Errors carry a Kind (which maps to an HTTP status), a user-safe Message, an
// operation for logs, and an optional wrapped cause. Handlers translate these
// into HTTP responses; everything below the transport layer just wraps and
// returns them. See docs/ERRORS is covered in docs/ARCHITECTURE.md.
package apperr

import (
	stderrors "errors"
	"fmt"
	"net/http"
)

// Kind classifies an error and determines its HTTP status.
type Kind string

const (
	KindInvalid      Kind = "invalid"      // 400
	KindUnauthorized Kind = "unauthorized" // 401
	KindForbidden    Kind = "forbidden"    // 403
	KindNotFound     Kind = "not_found"    // 404
	KindConflict     Kind = "conflict"     // 409
	KindInternal     Kind = "internal"     // 500
)

// Error is the application's typed error.
type Error struct {
	Kind    Kind   // classification
	Message string // user-safe message, returned to clients
	Op      string // operation name, for logs (not exposed to clients)
	Err     error  // wrapped cause, for logs (not exposed to clients)
}

func (e *Error) Error() string {
	switch {
	case e.Op != "" && e.Err != nil:
		return fmt.Sprintf("%s: %s: %v", e.Op, e.Message, e.Err)
	case e.Err != nil:
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	default:
		return e.Message
	}
}

// Unwrap exposes the wrapped cause to errors.Is / errors.As.
func (e *Error) Unwrap() error { return e.Err }

// New creates an Error with a kind and user-safe message.
func New(kind Kind, message string) *Error {
	return &Error{Kind: kind, Message: message}
}

// Wrap annotates an underlying error with a kind, operation, and user-safe message.
func Wrap(err error, kind Kind, op, message string) *Error {
	return &Error{Kind: kind, Op: op, Message: message, Err: err}
}

// HTTPStatus returns the HTTP status code for an error, defaulting to 500.
func HTTPStatus(err error) int {
	var e *Error
	if stderrors.As(err, &e) {
		switch e.Kind {
		case KindInvalid:
			return http.StatusBadRequest
		case KindUnauthorized:
			return http.StatusUnauthorized
		case KindForbidden:
			return http.StatusForbidden
		case KindNotFound:
			return http.StatusNotFound
		case KindConflict:
			return http.StatusConflict
		}
	}
	return http.StatusInternalServerError
}

// UserMessage returns a message safe to show clients. Unclassified errors get a
// generic message so internal details never leak.
func UserMessage(err error) string {
	var e *Error
	if stderrors.As(err, &e) && e.Message != "" {
		return e.Message
	}
	return "internal server error"
}
