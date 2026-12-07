package apperr

import (
	"errors"
	"maps"
	"net/http"
)

type Error struct {
	Status  int
	Code    string
	Message string
	Detail  map[string]any
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func BadRequest(message string) *Error {
	return New(http.StatusBadRequest, "PERMINTAAN_RUSAK", message)
}

func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, "TIDAK_TERAUTENTIKASI", message)
}

func Forbidden() *Error {
	return New(http.StatusForbidden, "DILARANG", "Peran Anda tidak boleh mengakses ini")
}

func PasswordChangeRequired() *Error {
	return New(http.StatusForbidden, "GANTI_SANDI_WAJIB", "Ganti kata sandi awal terlebih dahulu")
}

func NotFound(message string) *Error {
	return New(http.StatusNotFound, "TIDAK_DITEMUKAN", message)
}

func Conflict(code, message string) *Error {
	return New(http.StatusConflict, code, message)
}

func Validation(detail map[string]string) *Error {
	e := New(http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "Masukan tidak valid")
	if len(detail) > 0 {
		e.Detail = make(map[string]any, len(detail))
		for k, v := range detail {
			e.Detail[k] = v
		}
	}
	return e
}

func TooManyRequests() *Error {
	return New(http.StatusTooManyRequests, "TERLALU_BANYAK_PERMINTAAN", "Coba lagi nanti")
}

// With returns a copy; e is left unchanged.
func (e *Error) With(key string, value any) *Error {
	c := *e
	c.Detail = maps.Clone(e.Detail)
	if c.Detail == nil {
		c.Detail = map[string]any{}
	}
	c.Detail[key] = value
	return &c
}

func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}
