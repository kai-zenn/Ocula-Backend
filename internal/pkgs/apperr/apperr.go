package apperr

import (
	"errors"
	"net/http"
	"time"
)

type Code string

const (
	CodeBadRequest         Code = "BAD_REQUEST"
	CodeValidation         Code = "VALIDATION_ERROR"
	CodeUnauthenticated    Code = "UNAUTHENTICATED"
	CodeForbidden          Code = "FORBIDDEN"
	CodeNotFound           Code = "NOT_FOUND"
	CodeConflict           Code = "CONFLICT"
	CodeInvalidCredentials Code = "INVALID_CREDENTIALS"
	CodeAccountSuspended   Code = "ACCOUNT_SUSPENDED"
	CodeTokenExpired       Code = "TOKEN_EXPIRED"
	CodeTokenRevoked       Code = "TOKEN_REVOKED"
	CodeInternal           Code = "INTERNAL_ERROR"

	CodeRateLimited     Code = "RATE_LIMITED"
	CodePayloadTooLarge Code = "PAYLOAD_TOO_LARGE"
)

type Detail struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

type Error struct {
	Code       Code
	Message    string
	Status     int
	Details    []Detail
	RetryAfter time.Duration
	cause      error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return string(e.Code) + ": " + e.cause.Error()
	}
	return string(e.Code) + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.cause }

func New(code Code, status int, message string) *Error {
	return &Error{Code: code, Status: status, Message: message}
}

func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

func Validation(details ...Detail) *Error {
	e := New(CodeValidation, http.StatusBadRequest, "The request contains invalid fields.")
	e.Details = details
	return e
}

func BadRequest(message string, details ...Detail) *Error {
	if message == "" {
		message = "The request is invalid."
	}
	e := New(CodeBadRequest, http.StatusBadRequest, message)
	e.Details = details
	return e
}

func Unauthenticated() *Error {
	return New(CodeUnauthenticated, http.StatusUnauthorized, "Authentication is required.")
}

func Forbidden() *Error {
	return New(CodeForbidden, http.StatusForbidden, "You do not have access to this resource.")
}

func NotFound() *Error {
	return New(CodeNotFound, http.StatusNotFound, "The requested resource was not found.")
}

func Conflict(message string) *Error {
	return New(CodeConflict, http.StatusConflict, message)
}

func InvalidCredentials() *Error {
	return New(CodeInvalidCredentials, http.StatusUnauthorized, "Invalid credentials.")
}

func AccountSuspended() *Error {
	return New(CodeAccountSuspended, http.StatusForbidden, "This account is not active.")
}

func TokenExpired() *Error {
	return New(CodeTokenExpired, http.StatusUnauthorized, "The token has expired.")
}

func TokenRevoked() *Error {
	return New(CodeTokenRevoked, http.StatusUnauthorized, "The session is no longer valid.")
}

func RateLimited(retryAfter time.Duration) *Error {
	e := New(CodeRateLimited, http.StatusTooManyRequests, "Too many requests. Please try again later.")
	e.RetryAfter = retryAfter
	return e
}

func PayloadTooLarge() *Error {
	return New(CodePayloadTooLarge, http.StatusRequestEntityTooLarge, "The request body is too large.")
}

func Internal(cause error) *Error {
	e := New(CodeInternal, http.StatusInternalServerError, "An unexpected error occurred.")
	e.cause = cause
	return e
}
