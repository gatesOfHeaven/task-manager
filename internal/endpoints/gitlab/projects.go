package gitlab

import (
	"errors"
	"net/http"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/internal/resources/utils"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type ListGitLabProjectsEndpoint struct{}

func (ListGitLabProjectsEndpoint) GetPath() string    { return "/api/v1/gitlab/projects" }
func (ListGitLabProjectsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListGitLabProjectsEndpoint) GetSummary() string { return "List GitLab projects via OAuth2 token" }

func (ListGitLabProjectsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.GitLabProjectResponse] {
	token := string(req.Ctx.Request.Header.Cookie(utils.GitLabTokenCookie))
	if token == "" {
		return httplib.ErrUnauthorized[[]schemas.GitLabProjectResponse]("gitlab-not-connected")
	}

	s := gitlab.GitLabService{
		BaseUrl:    "https://gitlab.com",
		OAuthToken: token,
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
