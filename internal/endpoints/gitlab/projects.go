package gitlab

import (
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListGitLabProjectsEndpoint struct{}

func (ListGitLabProjectsEndpoint) GetPath() string    { return "/api/v1/gitlab/projects" }
func (ListGitLabProjectsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListGitLabProjectsEndpoint) GetSummary() string { return "List GitLab projects via OAuth2 token" }

func (ListGitLabProjectsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.GitLabProjectResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	account, err := dblib.Queries().GetOAuthAccountByUserAndProvider(req.Ctx, db.GetOAuthAccountByUserAndProviderParams{
		UserID:   me.ID,
		Provider: "gitlab",
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrUnauthorized[[]schemas.GitLabProjectResponse]("gitlab-not-connected")
		}
		return httplib.ErrInternal[[]schemas.GitLabProjectResponse](err)
	}

	s := gitlab.GitLabService{
		BaseUrl:    "https://gitlab.com",
		OAuthToken: account.AccessToken,
	}

	projects, err := s.FetchMemberProjects()
	if err != nil {
		if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
			return httplib.ErrUnauthorized[[]schemas.GitLabProjectResponse]("gitlab-token-invalid")
		}
		return httplib.ErrInternal[[]schemas.GitLabProjectResponse](err)
	}

	result := make([]schemas.GitLabProjectResponse, 0, len(projects))
	for _, p := range projects {
		result = append(result, schemas.GitLabProjectResponse{
			ID:                p.ID,
			Name:              p.Name,
			PathWithNamespace: p.PathWithNamespace,
			WebURL:            p.WebURL,
			HTTPURLToRepo:     p.HTTPURLToRepo,
		})
	}

	return httplib.Response[[]schemas.GitLabProjectResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "GitLab projects fetched"},
		Data:       result,
	}
}
