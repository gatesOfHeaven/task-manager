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

// https://auth.stackview.me/realms/app/protocol/openid-connect/auth?client_id=app&response_type=code&scope=openid&redirect_uri=https://stackview.me
type AuthByOTPEndpoint struct{}

func (AuthByOTPEndpoint) GetPath() string { return "/api/v1/auth" }
func (AuthByOTPEndpoint) GetMethod() string { return http.MethodPost }
func (AuthByOTPEndpoint) GetSummary() string {
	return "Get Access & Refresh Tokens pair by OTP code"
}

func (e AuthByOTPEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.AuthReqBody, pkg.None],
) httplib.Response[schemas.AuthResBody] {
	accessToken, refreshToken, err := integrations.AuthService.GetJwtPairByAuthCode(req.Body.Code)
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("failed to exchange OTP code for tokens")
		return e.unauthorizedResponse()
	}
	user, err := integrations.AuthService.AuthenticateUser(accessToken.Value)
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("failed to verify access token")
		return e.unauthorizedResponse()
	}

	utils.SetAccessTokenCookie(req.Ctx, accessToken.Value, accessToken.ExpiresInDuration())
	utils.SetRefreshTokenCookie(req.Ctx, refreshToken.Value, refreshToken.ExpiresInDuration())

	return httplib.Response[schemas.AuthResBody]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "OTP code verified successfully",
		},
		Data: schemas.AuthResBody{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			User:         user,
		},
	}
}

func (AuthByOTPEndpoint) unauthorizedResponse() httplib.Response[schemas.AuthResBody] {
	return httplib.Response[schemas.AuthResBody]{
		StatusCode: http.StatusUnauthorized,
		Message: httplib.ResponseMessage{
			Code: "unauthorized",
			Text: "Invalid OTP code",
		},
	}
}