package auth

import (
	"fmt"
	"net/http"
	"task-manager/app/resources/schemas"
	"task-manager/internal/db"
	"task-manager/lib"
	"task-manager/lib/httplib"
	"task-manager/lib/redislib"
)

type VerifyEmailEndpoint struct{}

func (_ VerifyEmailEndpoint) GetPath() string { return "/auth/code" }

func (_ VerifyEmailEndpoint) GetMethod() string { return http.MethodPut }

func (_ VerifyEmailEndpoint) GetSummary() string {
	return "Verify the user's email address using a 6-digit authentication code"
}

func (e VerifyEmailEndpoint) Handle(
	req httplib.Request[lib.None, lib.None, schemas.VerifyEmailReqBody, lib.None],
) httplib.Response[lib.None] {
	code, err := redislib.Client.Get(req.Ctx, fmt.Sprintf("auth-code:%s", req.Body.Email)).Result()
	if err != nil || code != req.Body.Code {
		return httplib.ResponseFromError(err, http.StatusBadRequest, "error.auth.code")
	}
	user, err := req.Db().CreateUser(req.Ctx, db.CreateUserParams{
		Name:     req.Body.Name,
		Email:    req.Body.Email,
		Password: req.Body.Password,
	})
	if err != nil {
		return httplib.ResponseFromError(err, http.StatusInternalServerError, "error.user.create")
	}
	return e.successResponse()
}

func (e VerifyEmailEndpoint) successResponse() httplib.Response[lib.None] {
	return httplib.Response[lib.None]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Email verified successfully",
		},
		Data: lib.None{},
	}
}
