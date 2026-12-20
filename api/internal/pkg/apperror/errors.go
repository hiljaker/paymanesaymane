package apperror

import (
	"fmt"
	"net/http"
)

// Error membawa status HTTP, kode error stabil, pesan untuk pengguna, dan error internal.
type Error struct {
	Status  int
	Code    string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Code, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error {
	return e.Err
}

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func Wrap(err error, status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message, Err: err}
}

func BadRequest(code, message string) *Error {
	return New(http.StatusBadRequest, code, message)
}

func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, "UNAUTHENTICATED", message)
}

func Forbidden(code, message string) *Error {
	return New(http.StatusForbidden, code, message)
}

func NotFound(message string) *Error {
	return New(http.StatusNotFound, "NOT_FOUND", message)
}

func Conflict(code, message string) *Error {
	return New(http.StatusConflict, code, message)
}

func TooManyRequests() *Error {
	return New(http.StatusTooManyRequests, "TOO_MANY_REQUESTS", "Terlalu banyak percobaan. Coba lagi sebentar lagi.")
}

func TooLarge(code, message string) *Error {
	return New(http.StatusRequestEntityTooLarge, code, message)
}

func Internal(err error) *Error {
	return Wrap(err, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Terjadi kesalahan pada server.")
}
