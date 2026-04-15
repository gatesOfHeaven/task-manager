package httplib

import (
	"fmt"
	"net/http"
	"task-manager/pkg"
	"task-manager/pkg/loglib"
)

func ErrBadRequest[R any](msg string) Response[R] {
	return Response[R]{
		StatusCode: http.StatusBadRequest,
		Message:    ResponseMessage{Code: "bad-request", Text: msg},
		Data:       pkg.Zero[R](),
	}
}

func ErrUnauthorized[R any](msg string) Response[R] {
	return Response[R]{
		StatusCode: http.StatusUnauthorized,
		Message:    ResponseMessage{Code: "unauthorized", Text: msg},
		Data:       pkg.Zero[R](),
	}
}

func ErrForbidden[R any](msg string) Response[R] {
	return Response[R]{
		StatusCode: http.StatusForbidden,
		Message:    ResponseMessage{Code: "forbidden", Text: msg},
		Data:       pkg.Zero[R](),
	}
}

func ErrNotFound[R any](msg string) Response[R] {
	return Response[R]{
		StatusCode: http.StatusNotFound,
		Message:    ResponseMessage{Code: "not-found", Text: msg},
		Data:       pkg.Zero[R](),
	}
}

func ErrConflict[R any](msg string) Response[R] {
	return Response[R]{
		StatusCode: http.StatusConflict,
		Message:    ResponseMessage{Code: "conflict", Text: msg},
		Data:       pkg.Zero[R](),
	}
}

func ErrUnprocessable[R any](msg string) Response[R] {
	return Response[R]{
		StatusCode: http.StatusUnprocessableEntity,
		Message:    ResponseMessage{Code: "unprocessable", Text: msg},
		Data:       pkg.Zero[R](),
	}
}

func ErrInternal[R any](err error) Response[R] {
	loglib.Logger.Error().Err(err).Msg("Internal server error")
	return Response[R]{
		StatusCode: http.StatusInternalServerError,
		Message:    ResponseMessage{
			Code: "internal-error",
			Text: fmt.Sprintf("Internal server error: %s", err.Error()),
		},
		Data:       pkg.Zero[R](),
	}
}
