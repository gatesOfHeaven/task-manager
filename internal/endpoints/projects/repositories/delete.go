package repositories

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteRepositoryEndpoint struct{}

func (DeleteRepositoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}"
}
func (DeleteRepositoryEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeleteRepositoryEndpoint) GetSummary() string { return "Delete a repository" }

func (DeleteRepositoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	repositoryID := httplib.Resolve[db.Repository](req.Ctx).ID
	if _, err := dblib.Queries().DeleteRepository(req.Ctx, repositoryID); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
