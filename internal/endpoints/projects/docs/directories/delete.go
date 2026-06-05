package directories

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteDirectoryEndpoint struct{}

func (DeleteDirectoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/directories/{dirId}"
}
func (DeleteDirectoryEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeleteDirectoryEndpoint) GetSummary() string { return "Delete a documentation directory" }

func (DeleteDirectoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	dir := httplib.Resolve[db.DocDirectory](req.Ctx)
	if err := dblib.Queries().SoftDeleteDirectoryTree(req.Ctx, dir.ID); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
