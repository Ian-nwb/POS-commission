// Package apperror defines transport-agnostic errors that services return.
// The HTTP layer maps Kind to a status code.
package apperror

import "fmt"

type Kind int

const (
	KindBadRequest Kind = iota + 1
	KindValidation
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindTooMany
)

type Error struct {
	Kind    Kind              `json:"-"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

func New(kind Kind, code, msg string) *Error { return &Error{Kind: kind, Code: code, Message: msg} }

func BadRequest(code, msg string) *Error { return New(KindBadRequest, code, msg) }
func Unauthorized(msg string) *Error     { return New(KindUnauthorized, "UNAUTHORIZED", msg) }
func Forbidden(msg string) *Error        { return New(KindForbidden, "FORBIDDEN", msg) }
func Conflict(code, msg string) *Error   { return New(KindConflict, code, msg) }

func NotFound(what string) *Error {
	return New(KindNotFound, "NOT_FOUND", what+" not found")
}

func Validation(fields map[string]string) *Error {
	return &Error{Kind: KindValidation, Code: "VALIDATION_FAILED", Message: "Some fields are invalid.", Fields: fields}
}

// Field is a single-field validation error.
func Field(field, msg string) *Error { return Validation(map[string]string{field: msg}) }
