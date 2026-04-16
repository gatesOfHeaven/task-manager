package auth

import (
	"net/http"
	"task-manager/internal/integrations"
	"task-manager/internal/resources/schemas"
	"task-manager/internal/resources/utils"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type RefreshTokensEndpoint struct{}

func (RefreshTokensEndpoint) GetPath() string   { return "/api/v1/auth" }
func (RefreshTokensEndpoint) GetMethod() string { return http.MethodPut }
func (RefreshTokensEndpoint) GetSummary() string {
	return "Get new tokens pair by Refresh Token"
}

func (e RefreshTokensEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, schemas.RefreshTokenReqHeaders],
) httplib.Response[schemas.AuthResponse] {
	accessToken, refreshToken, err := integrations.AuthService.GetJwtPairByRefreshToken(req.Headers.RefreshToken)
	unauthorized := httplib.ErrUnauthorized[schemas.AuthResponse]("Invalid Refresh Token")
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("failed to refresh tokens pair")
		return unauthorized
	}
	user, err := integrations.AuthService.AuthenticateUser(accessToken.Value)
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("failed to verify access token")
		return unauthorized
	}

	utils.ClearAccessTokenCookie(req.Ctx)
	utils.ClearRefreshTokenCookie(req.Ctx)
	utils.SetAccessTokenCookie(req.Ctx, accessToken.Value, accessToken.ExpiresInDuration())
	utils.SetRefreshTokenCookie(req.Ctx, refreshToken.Value, refreshToken.ExpiresInDuration())

	return httplib.Response[schemas.AuthResponse]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Token pair refreshed successfully",
		},
		Data: schemas.AuthResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			User:         user,
		},
	}
}
