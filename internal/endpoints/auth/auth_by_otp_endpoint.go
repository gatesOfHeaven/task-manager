package auth

import (
	"net/http"
	"task-manager/internal/integrations"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

// http://localhost:8080/realms/app/protocol/openid-connect/auth?client_id=app&response_type=code&scope=openid&redirect_uri=http://localhost:3000/callback
type AuthByOTPEndpoint struct{}

func (_ AuthByOTPEndpoint) GetPath() string { return "/auth" }

func (_ AuthByOTPEndpoint) GetMethod() string { return http.MethodPost }

func (_ AuthByOTPEndpoint) GetSummary() string {
	return "Get Access Token by OTP code"
}

func (_ AuthByOTPEndpoint) GetMiddlewares() []httplib.Middleware { return httplib.NoMiddlewares() }

func (e AuthByOTPEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.AuthByOTPReqBody, pkg.None],
) httplib.Response[schemas.AuthByOTPResBody] {
	accessToken, refreshToken, err := integrations.AuthService.GetAccessRefreshJwtsByAuthCode(req.Body.Code)
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("failed to exchange OTP code for tokens")
		return e.unauthorizedResponse()
	}
	user, err := integrations.AuthService.AuthenticateUser(accessToken.Value)
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("failed to verify access token")
		return e.unauthorizedResponse()
	}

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