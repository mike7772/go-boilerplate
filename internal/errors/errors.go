package errors

import "net/http"

type AppError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func New(code int, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func NotFound(msg string) *AppError       { return New(http.StatusNotFound, msg, nil) }
func BadRequest(msg string) *AppError     { return New(http.StatusBadRequest, msg, nil) }
func Unauthorized(msg string) *AppError   { return New(http.StatusUnauthorized, msg, nil) }
func Forbidden(msg string) *AppError      { return New(http.StatusForbidden, msg, nil) }
func Internal(err error) *AppError        { return New(http.StatusInternalServerError, "internal server error", err) }
func Conflict(msg string) *AppError       { return New(http.StatusConflict, msg, nil) }
