package projects

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteProjectEndpoint struct{}

func (DeleteProjectEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}"
}
func (DeleteProjectEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeleteProjectEndpoint) GetSummary() string { return "Soft-delete a project" }

func (DeleteProjectEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	projectID := httplib.GetFromCtx[db.Project](req.Ctx).ID
	if _, err := dblib.Queries().DeleteProject(req.Ctx, projectID); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
