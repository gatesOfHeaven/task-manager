package gitlab

import (
	"net/http"
	"strings"
	"task-manager/internal/db"
	"task-manager/internal/integrations"
	"task-manager/internal/resources/utils"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ConnectGitLabEndpoint struct{}

func (ConnectGitLabEndpoint) GetPath() string    { return "/api/v1/gitlab/connect" }
func (ConnectGitLabEndpoint) GetMethod() string  { return http.MethodPost }
func (ConnectGitLabEndpoint) GetSummary() string { return "Exchange Keycloak session for GitLab OAuth2 token and persist in database" }

func (ConnectGitLabEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	keycloakToken := string(req.Ctx.Request.Header.Cookie(utils.AccessTokenCookie))
	if keycloakToken == "" {
		keycloakToken = strings.TrimPrefix(
			string(req.Ctx.Request.Header.Peek("Authorization")),
			"Bearer ",
		)
	}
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

	me := httplib.Resolve[db.User](req.Ctx)

	existing, err := dblib.Queries().GetOAuthAccountByUserAndProvider(req.Ctx, db.GetOAuthAccountByUserAndProviderParams{
		UserID:   me.ID,
		Provider: "gitlab",
	})
	if err != nil && !dblib.NoRowsErr(err) {
		return httplib.ErrInternal[pkg.None](err)
	}

	if dblib.NoRowsErr(err) {
		_, err = dblib.Queries().CreateOAuthAccount(req.Ctx, db.CreateOAuthAccountParams{
			UserID:      me.ID,
			Provider:    "gitlab",
			AccessToken: gitlabToken,
		})
	} else {
		_, err = dblib.Queries().UpdateOAuthAccountTokens(req.Ctx, db.UpdateOAuthAccountTokensParams{
			ID:          existing.ID,
			AccessToken: gitlabToken,
			RefreshToken: existing.RefreshToken,
		})
	}
	if err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "GitLab connected"},
	}
}
