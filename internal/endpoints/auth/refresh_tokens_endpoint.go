package auth

import (
	"net/http"
	"task-manager/internal/integrations"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type RefreshTokensEndpoint struct{}

func (_ RefreshTokensEndpoint) GetPath() string { return "/auth" }

func (_ RefreshTokensEndpoint) GetMethod() string { return http.MethodPut }

func (_ RefreshTokensEndpoint) GetSummary() string {
	return "Get new tokens pair by Refresh Token"
}

func (_ RefreshTokensEndpoint) GetMiddlewares() []httplib.Middleware { return httplib.NoMiddlewares() }

func (e RefreshTokensEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.RefreshTokensReqBody, pkg.None],
) httplib.Response[schemas.AuthResBody] {
	accessToken, refreshToken, err := integrations.AuthService.GetJwtPairByRefreshToken(req.Body.RefreshToken)
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("failed to refresh tokens pair")
		return e.unauthorizedResponse()
	}
	user, err := integrations.AuthService.AuthenticateUser(accessToken.Value)
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("failed to verify access token")
		return e.unauthorizedResponse()
	}

	return httplib.Response[schemas.AuthResBody]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Token pair refreshed successfully",
		},
		Data: schemas.AuthResBody{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			User:         user,
		},
	}
}

func (_ RefreshTokensEndpoint) unauthorizedResponse() httplib.Response[schemas.AuthResBody] {
	return httplib.Response[schemas.AuthResBody]{
		StatusCode: http.StatusUnauthorized,
		Message: httplib.ResponseMessage{
			Code: "unauthorized",
			Text: "Invalid Refresh Token",
		},
	}
}
