package auth

import (
	"net/http"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/middleware"
)

type RefreshEndpoint struct{}

func (RefreshEndpoint) GetPath() string    { return "/api/v1/auth/refresh" }
func (RefreshEndpoint) GetMethod() string  { return "POST" }
func (RefreshEndpoint) GetSummary() string { return "Refresh access token" }

func (RefreshEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	invalid := httplib.Response[pkg.None]{
		StatusCode: http.StatusUnauthorized,
		Message:    httplib.ResponseMessage{Code: "unauthorized", Text: "Invalid or expired refresh token"},
	}

	tokenStr := string(req.Ctx.Request.Header.Cookie(middleware.RefreshTokenCookie))
	if tokenStr == "" {
		return invalid
	}

	payload, err := authlib.VerifyRefreshToken(tokenStr)
	if err != nil {
		return invalid
	}

	newAccess, err := authlib.GenerateAccessToken(payload.UserID, payload.Email)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	newRefresh, _, err := authlib.GenerateRefreshToken(payload.UserID, payload.Email)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	middleware.SetAccessTokenCookie(req.Ctx, newAccess, envlib.JWTConfig.GetAccessExpiry())
	middleware.SetRefreshTokenCookie(req.Ctx, newRefresh, envlib.JWTConfig.GetRefreshExpiry())

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Token refreshed"},
	}
}
