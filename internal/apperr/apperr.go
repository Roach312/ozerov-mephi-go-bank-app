// Package apperr defines an HTTP-aware error type shared by the service and
// handler layers so business errors map cleanly onto status codes.
package apperr

import "net/http"

// Error carries an HTTP status alongside a user-facing message.
type Error struct {
	Status  int    `json:"-"`
	Message string `json:"error"`
}

func (e *Error) Error() string { return e.Message }

// New builds an Error with an explicit status code.
func New(status int, message string) *Error {
	return &Error{Status: status, Message: message}
}

// Convenience constructors for common cases.
func BadRequest(msg string) *Error   { return New(http.StatusBadRequest, msg) }
func Unauthorized(msg string) *Error  { return New(http.StatusUnauthorized, msg) }
func Forbidden(msg string) *Error     { return New(http.StatusForbidden, msg) }
func NotFound(msg string) *Error      { return New(http.StatusNotFound, msg) }
func Conflict(msg string) *Error      { return New(http.StatusConflict, msg) }
func Internal(msg string) *Error      { return New(http.StatusInternalServerError, msg) }
