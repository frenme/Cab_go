package platform

import (
	"errors"
	"net/http"
)

type Error struct {
	Status int
	Msg    string
}

func (e *Error) Error() string {
	return e.Msg
}

func Bad(msg string) error {
	return &Error{Status: http.StatusBadRequest, Msg: msg}
}

func NotFound(msg string) error {
	return &Error{Status: http.StatusNotFound, Msg: msg}
}

func Forbidden(msg string) error {
	return &Error{Status: http.StatusForbidden, Msg: msg}
}

func Conflict(msg string) error {
	return &Error{Status: http.StatusConflict, Msg: msg}
}

func Unavailable(msg string) error {
	return &Error{Status: http.StatusServiceUnavailable, Msg: msg}
}

func Describe(err error) (int, string) {
	var known *Error
	if errors.As(err, &known) {
		return known.Status, known.Msg
	}
	return http.StatusInternalServerError, "internal error"
}
