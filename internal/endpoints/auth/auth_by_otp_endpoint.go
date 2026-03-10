package auth

import (
	"net/http"
	"task-manager/internal/resources/integrations"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

// http://localhost:8080/realms/app/protocol/openid-connect/auth?client_id=app&response_type=code&scope=openid&redirect_uri=http://localhost:3000/callback
type AuthByOTPEndpoint struct{}

func (_ AuthByOTPEndpoint) GetPath() string { return "/auth" }

func (_ AuthByOTPEndpoint) GetMethod() string { return http.MethodPost }

func (_ AuthByOTPEndpoint) GetSummary() string {
	return "Get Access Token by OTP code"
}

func (e AuthByOTPEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.AuthByOTPReqBody, pkg.None],
) httplib.Response[schemas.AuthByOTPResBody] {
	authService := integrations.AuthService{}
	accessToken, refreshToken, err := authService.GetAccessRefreshJwtsByAuthCode(req.Body.Code)
	if err != nil { return e.unauthorizedResponse() }
	user, err := authService.UserFromToken(accessToken.Value)
	if err != nil { return e.unauthorizedResponse() }

	return httplib.Response[schemas.AuthByOTPResBody]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "OTP code verified successfully",
		},
		Data: schemas.AuthByOTPResBody{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			User:         user,
		},
	}
}

func (_ AuthByOTPEndpoint) unauthorizedResponse() httplib.Response[schemas.AuthByOTPResBody] {
	return httplib.Response[schemas.AuthByOTPResBody]{
		StatusCode: http.StatusUnauthorized,
		Message: httplib.ResponseMessage{
			Code: "unauthorized",
			Text: "Invalid OTP code",
		},
	}
}