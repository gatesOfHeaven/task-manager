package directories

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type GetRootDirectoryEndpoint struct{}

func (GetRootDirectoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/directories/root"
}
func (GetRootDirectoryEndpoint) GetMethod() string  { return http.MethodGet }
func (GetRootDirectoryEndpoint) GetSummary() string { return "Get the root documentation directory" }

func (GetRootDirectoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.DirectoryResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)

	dir, err := dblib.Queries().GetRootDirectory(req.Ctx, project.ID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.DirectoryResponse]("Root directory not found")
		}
		return httplib.ErrInternal[schemas.DirectoryResponse](err)
	}

	return httplib.Response[schemas.DirectoryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data:       toDirectoryResponse(dir),
	}
}
