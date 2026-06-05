package files

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type GetFileEndpoint struct{}

func (GetFileEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/files/{fileId}"
}
func (GetFileEndpoint) GetMethod() string  { return http.MethodGet }
func (GetFileEndpoint) GetSummary() string { return "Get a documentation file" }

func (GetFileEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.FileResponse] {
	file := httplib.Resolve[db.DocFile](req.Ctx)
	return httplib.Response[schemas.FileResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data:       toFileResponse(file),
	}
}
