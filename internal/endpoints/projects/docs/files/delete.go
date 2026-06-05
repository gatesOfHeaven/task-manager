package files

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteFileEndpoint struct{}

func (DeleteFileEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/files/{fileId}"
}
func (DeleteFileEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeleteFileEndpoint) GetSummary() string { return "Delete a documentation file" }

func (DeleteFileEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	fileID := httplib.Resolve[db.DocFile](req.Ctx).ID
	if _, err := dblib.Queries().DeleteFile(req.Ctx, fileID); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
