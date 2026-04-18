package repositories

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type GetRepositoryEndpoint struct{}

func (GetRepositoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}"
}
func (GetRepositoryEndpoint) GetMethod() string  { return http.MethodGet }
func (GetRepositoryEndpoint) GetSummary() string { return "Get a repository by ID" }

func (GetRepositoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.RepositoryResponse] {
	repository := httplib.Resolve[db.Repository](req.Ctx)
	return httplib.Response[schemas.RepositoryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data:       toRepositoryResponse(repository),
	}
}
