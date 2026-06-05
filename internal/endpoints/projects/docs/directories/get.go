package directories

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type GetDirectoryEndpoint struct{}

func (GetDirectoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/directories/{dirId}"
}
func (GetDirectoryEndpoint) GetMethod() string  { return http.MethodGet }
func (GetDirectoryEndpoint) GetSummary() string { return "Get a documentation directory" }

func (GetDirectoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.DirectoryResponse] {
	dir := httplib.Resolve[db.DocDirectory](req.Ctx)
	return httplib.Response[schemas.DirectoryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data:       toDirectoryResponse(dir),
	}
}
