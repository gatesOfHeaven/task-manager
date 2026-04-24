package gitlab

import (
	"net/http"
	"task-manager/internal/integrations"
	"task-manager/internal/resources/utils"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type ConnectGitLabEndpoint struct{}

func (ConnectGitLabEndpoint) GetPath() string    { return "/api/v1/gitlab/connect" }
func (ConnectGitLabEndpoint) GetMethod() string  { return http.MethodPost }
func (ConnectGitLabEndpoint) GetSummary() string { return "Exchange Keycloak session for GitLab OAuth2 token and store in cookie" }

func (ConnectGitLabEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	keycloakToken := string(req.Ctx.Request.Header.Cookie(utils.AccessTokenCookie))
	if keycloakToken == "" {
		return httplib.ErrUnauthorized[pkg.None]("Missing session token")
	}

	gitlabToken, err := integrations.AuthService.GetIdentityProviderToken("gitlab", keycloakToken)
	if err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}
	if gitlabToken == "" {
		return httplib.ErrUnauthorized[pkg.None]("gitlab-not-connected")
	}

	utils.SetGitLabTokenCookie(req.Ctx, gitlabToken)
	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "GitLab connected"},
	}
}
