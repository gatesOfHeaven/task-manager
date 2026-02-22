package auth

import (
	"fmt"
	"net/http"
	"task-manager/app/resources/mails"
	"task-manager/app/resources/schemas"
	"task-manager/lib"
	"task-manager/lib/httplib"
	"task-manager/lib/redislib"
	"time"
)

type SendAuthCodeEndpoint struct{}

func (_ SendAuthCodeEndpoint) GetPath() string { return "/auth/code" }

func (_ SendAuthCodeEndpoint) GetMethod() string { return http.MethodPost }

func (_ SendAuthCodeEndpoint) GetSummary() string {
	return "Send an 6-digit authentication code to the user's email"
}

func (e SendAuthCodeEndpoint) Handle(
	req httplib.Request[lib.None, lib.None, schemas.SendAuthCodeReqBody, lib.None],
) httplib.Response[lib.None] {
	code, err := mails.SendAuthCodeEmail(req.Body.Email)
	if err != nil {
		return httplib.ResponseFromError(err, http.StatusInternalServerError, "error.email")
	}
	redislib.Client.Set(req.Ctx, fmt.Sprintf("auth-code:%s", req.Body.Email), code, 10*time.Minute)
	return e.successResponse()
}

func (e SendAuthCodeEndpoint) successResponse() httplib.Response[lib.None] {
	return httplib.Response[lib.None]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Authentication code sent to your email",
		},
		Data: lib.None{},
	}
}
