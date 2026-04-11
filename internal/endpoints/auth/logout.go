package auth

import (
	"net/http"
	"task-manager/internal/integrations"
	"task-manager/internal/resources/schemas"
	"task-manager/internal/resources/utils"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type LogoutEndpoint struct{}

func (LogoutEndpoint) GetPath() string    { return "/api/v1/auth" }
func (LogoutEndpoint) GetMethod() string  { return http.MethodDelete }
func (LogoutEndpoint) GetSummary() string { return "Logout and invalidate refresh token" }

func (LogoutEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, schemas.RefreshTokenReqHeaders],
) httplib.Response[pkg.None] {
	if err := integrations.AuthService.TerminateSession(req.Headers.RefreshToken); err != nil {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusUnauthorized,
			Message:    httplib.ResponseMessage{Code: "unauthorized", Text: "Invalid or expired refresh token"},
		}
	}

	utils.ClearAccessTokenCookie(req.Ctx)
	utils.ClearRefreshTokenCookie(req.Ctx)
	return httplib.Response[pkg.None]{
		StatusCode: http.StatusNoContent,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Logged out"},
	}
}
