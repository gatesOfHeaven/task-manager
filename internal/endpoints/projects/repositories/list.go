package repositories

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListRepositoriesEndpoint struct{}

func (ListRepositoriesEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories"
}
func (ListRepositoriesEndpoint) GetMethod() string  { return http.MethodGet }
func (ListRepositoriesEndpoint) GetSummary() string { return "List project repositories" }

func (e ListRepositoriesEndpoint) Handle(
	req httplib.Request[pkg.None, schemas.ListRepositoriesQuery, pkg.None, pkg.None],
) httplib.Response[[]schemas.RepositoryResponse] {
	projectID := httplib.Resolve[db.Project](req.Ctx).ID

	var (
		repositories []db.Repository
		err          error
	)

	switch req.QueryParams.Actives {
	case "true":
		repositories, err = dblib.Queries().ListActiveRepositoriesByProject(req.Ctx, projectID)
	case "false":
		repositories, err = dblib.Queries().ListExpiredRepositoriesByProject(req.Ctx, projectID)
	default:
		repositories, err = dblib.Queries().ListRepositoriesByProject(req.Ctx, projectID)
	}
	if err != nil {
		if dblib.NoRowsErr(err) {
			return e.successResponse([]db.Repository{})
		}
		return httplib.ErrInternal[[]schemas.RepositoryResponse](err)
	}

	return e.successResponse(repositories)
}

func (ListRepositoriesEndpoint) successResponse(repositories []db.Repository) httplib.Response[[]schemas.RepositoryResponse] {
	result := make([]schemas.RepositoryResponse, 0, len(repositories))
	for _, repository := range repositories {
		result = append(result, toRepositoryResponse(repository))
	}

	return httplib.Response[[]schemas.RepositoryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Repositories retrieved"},
		Data:       result,
	}
}
