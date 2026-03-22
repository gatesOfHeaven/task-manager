package auth

import (
	"net/http"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/middleware"
)

type LogoutEndpoint struct{}

func (LogoutEndpoint) GetPath() string    { return "/api/v1/auth/logout" }
func (LogoutEndpoint) GetMethod() string  { return "POST" }
func (LogoutEndpoint) GetSummary() string { return "Logout and clear session cookies" }

func (LogoutEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	middleware.ClearAccessTokenCookie(req.Ctx)
	middleware.ClearRefreshTokenCookie(req.Ctx)

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusNoContent,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Logged out"},
	}
}
