package apperr

import (
	"errors"
	"net/http"
	"time"
)

// Code merepresentasikan kode error standar aplikasi yang dikirim ke client.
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

// Detail menyimpan informasi kesalahan validasi pada field tertentu.
type Detail struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// Error membungkus error aplikasi beserta status HTTP dan penyebab internalnya.
type Error struct {
	Code       Code
	Message    string
	Status     int
	Details    []Detail
	RetryAfter time.Duration
	cause      error
}

// Error mengembalikan representasi teks error untuk kebutuhan logging internal.
func (e *Error) Error() string {
	if e.cause != nil {
		return string(e.Code) + ": " + e.cause.Error()
	}
	return string(e.Code) + ": " + e.Message
}

// Unwrap mengembalikan error asli yang dibungkus oleh Error.
func (e *Error) Unwrap() error { return e.cause }

// New membuat instance Error baru dengan kode, status HTTP, dan pesan client.
func New(code Code, status int, message string) *Error {
	return &Error{Code: code, Status: status, Message: message}
}

// As mengekstrak *Error dari rantai error jika tersedia.
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// Validation membuat error 400 untuk kegagalan validasi field input.
func Validation(details ...Detail) *Error {
	e := New(CodeValidation, http.StatusBadRequest, "Permintaan mengandung field yang tidak valid.")
	e.Details = details
	return e
}

// BadRequest membuat error 400 dengan pesan khusus atau pesan default.
func BadRequest(message string, details ...Detail) *Error {
	if message == "" {
		message = "Permintaan tidak valid."
	}
	e := New(CodeBadRequest, http.StatusBadRequest, message)
	e.Details = details
	return e
}

// Unauthenticated membuat error 401 ketika autentikasi tidak ada atau tidak sah.
func Unauthenticated() *Error {
	return New(CodeUnauthenticated, http.StatusUnauthorized, "Autentikasi diperlukan.")
}

// Forbidden membuat error 403 ketika pengguna tidak memiliki hak akses.
func Forbidden() *Error {
	return New(CodeForbidden, http.StatusForbidden, "Anda tidak memiliki akses ke sumber daya ini.")
}

// NotFound membuat error 404 ketika data atau endpoint tidak ditemukan.
func NotFound() *Error {
	return New(CodeNotFound, http.StatusNotFound, "Sumber daya yang diminta tidak ditemukan.")
}

// Conflict membuat error 409 ketika terjadi benturan status atau duplikasi data.
func Conflict(message string) *Error {
	return New(CodeConflict, http.StatusConflict, message)
}

// InvalidCredentials membuat error 401 ketika email/kode siswa atau kata sandi/PIN salah.
func InvalidCredentials() *Error {
	return New(CodeInvalidCredentials, http.StatusUnauthorized, "Kredensial tidak valid.")
}

// AccountSuspended membuat error 403 ketika status akun tidak aktif.
func AccountSuspended() *Error {
	return New(CodeAccountSuspended, http.StatusForbidden, "Akun ini tidak aktif.")
}

// TokenExpired membuat error 401 ketika access token atau refresh token telah kedaluwarsa.
func TokenExpired() *Error {
	return New(CodeTokenExpired, http.StatusUnauthorized, "Token telah kedaluwarsa.")
}

// TokenRevoked membuat error 401 ketika sesi atau refresh token telah dicabut.
func TokenRevoked() *Error {
	return New(CodeTokenRevoked, http.StatusUnauthorized, "Sesi sudah tidak valid.")
}

// RateLimited membuat error 429 beserta durasi tunggu sebelum percobaan ulang.
func RateLimited(retryAfter time.Duration) *Error {
	e := New(CodeRateLimited, http.StatusTooManyRequests, "Terlalu banyak permintaan. Silakan coba lagi nanti.")
	e.RetryAfter = retryAfter
	return e
}

// PayloadTooLarge membuat error 413 ketika ukuran body melebihi batas server.
func PayloadTooLarge() *Error {
	return New(CodePayloadTooLarge, http.StatusRequestEntityTooLarge, "Ukuran body permintaan terlalu besar.")
}

// Internal membungkus error tak terduga menjadi error 500 tanpa membocorkan detail teknis.
func Internal(cause error) *Error {
	e := New(CodeInternal, http.StatusInternalServerError, "Terjadi kesalahan tak terduga pada server.")
	e.cause = cause
	return e
}
