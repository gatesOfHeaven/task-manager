package auth

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/middleware"
	"task-manager/pkg/redislib"
)

type LogoutEndpoint struct{}

func (LogoutEndpoint) GetPath() string    { return "/api/v1/auth/logout" }
func (LogoutEndpoint) GetMethod() string  { return "POST" }
func (LogoutEndpoint) GetSummary() string { return "Logout and invalidate refresh token" }

func (LogoutEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.LogoutBody, pkg.None],
) httplib.Response[pkg.None] {
	payload, err := authlib.VerifyRefreshToken(req.Body.RefreshToken)
	if err != nil {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusUnauthorized,
			Message:    httplib.ResponseMessage{Code: "unauthorized", Text: "Invalid or expired refresh token"},
		}
	}

	redislib.Client.Del(context.Background(), "refresh:"+payload.JTI)
	middleware.ClearAccessTokenCookie(req.Ctx)

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusNoContent,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Logged out"},
	}
}

