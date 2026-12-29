package httpx

import (
	"errors"
	"net/http"

	"github.com/raressamo/VulnBoard/internal/contracts"
)

type Error struct {
	Status  int               `json:"-"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func (e *Error) Error() string {
	return e.Code + ": " + e.Message
}

func InvalidFields(fields map[string]string) *Error {
	return &Error{
		Status:  http.StatusBadRequest,
		Code:    "INVALID_DATA",
		Message: "Datele trimise nu sunt valide.",
		Fields:  fields,
	}
}

func Unauthorized(message string) *Error {
	return &Error{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: message}
}

func Forbidden(message string) *Error {
	return &Error{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: message}
}

func NotFound(message string) *Error {
	return &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: message}
}

func Conflict(code, message string) *Error {
	return &Error{Status: http.StatusConflict, Code: code, Message: message}
}

func toError(err error) *Error {
	var known *Error
	if errors.As(err, &known) {
		return known
	}
	if errors.Is(err, contracts.ErrNotFound) {
		return NotFound("Resursa nu există.")
	}
	return &Error{
		Status:  http.StatusInternalServerError,
		Code:    "INTERNAL_ERROR",
		Message: "A apărut o eroare. Încearcă din nou.",
	}
}
