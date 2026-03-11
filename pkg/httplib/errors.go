package httplib

import (
	"net/http"
	"task-manager/pkg"
)

func ErrUnauthorized(msg string) Response[pkg.None] {
	return Response[pkg.None]{
		StatusCode: http.StatusUnauthorized,
		Message:    ResponseMessage{Code: "unauthorized", Text: msg},
		Data:       pkg.None{},
	}
}

func ErrForbidden(msg string) Response[pkg.None] {
	return Response[pkg.None]{
		StatusCode: http.StatusForbidden,
		Message:    ResponseMessage{Code: "forbidden", Text: msg},
		Data:       pkg.None{},
	}
}

func ErrNotFound(msg string) Response[pkg.None] {
	return Response[pkg.None]{
		StatusCode: http.StatusNotFound,
		Message:    ResponseMessage{Code: "not-found", Text: msg},
		Data:       pkg.None{},
	}
}

func ErrConflict(msg string) Response[pkg.None] {
	return Response[pkg.None]{
		StatusCode: http.StatusConflict,
		Message:    ResponseMessage{Code: "conflict", Text: msg},
		Data:       pkg.None{},
	}
}

func ErrInternal() Response[pkg.None] {
	return Response[pkg.None]{
		StatusCode: http.StatusInternalServerError,
		Message:    ResponseMessage{Code: "internal-error", Text: "Internal server error"},
		Data:       pkg.None{},
	}
}
