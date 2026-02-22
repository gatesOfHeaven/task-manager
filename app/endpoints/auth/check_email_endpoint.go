package auth

import (
	"net/http"
	"task-manager/app/resources/schemas"
	"task-manager/lib"
	"task-manager/lib/httplib"

	"github.com/jackc/pgx/v5"
)

type CheckEmailEndpoint struct{}

func (_ CheckEmailEndpoint) GetPath() string { return "/auth/email" }

func (_ CheckEmailEndpoint) GetMethod() string { return http.MethodGet }

func (_ CheckEmailEndpoint) GetSummary() string {
	return "Check if an email is already registered"
}

func (e CheckEmailEndpoint) Handle(
	req httplib.Request[lib.None, schemas.CheckEmailReqQuery, lib.None, lib.None],
) httplib.Response[lib.None] {
	_, err := req.Db().GetUserByEmail(req.Ctx, req.QueryParams.Email)
	if err == nil || err != pgx.ErrNoRows {
		return httplib.ResponseFromError(err, http.StatusConflict, "error.email.taken")
	} else if err != nil && err != pgx.ErrNoRows {
		return httplib.ResponseFromError(err, http.StatusInternalServerError, "error.unknown")
	}

	return e.successResponse()
}

func (e CheckEmailEndpoint) successResponse() httplib.Response[lib.None] {
	return httplib.Response[lib.None]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Email checked successfully",
		},
		Data: lib.None{},
	}
}
