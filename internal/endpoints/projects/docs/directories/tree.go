package directories

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type GetDirectoryTreeEndpoint struct{}

func (GetDirectoryTreeEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/directories/{dirId}/tree"
}
func (GetDirectoryTreeEndpoint) GetMethod() string  { return http.MethodGet }
func (GetDirectoryTreeEndpoint) GetSummary() string { return "Get a documentation directory tree" }

func (GetDirectoryTreeEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.DirectoryTreeResponse] {
	root := httplib.Resolve[db.DocDirectory](req.Ctx)
	project := httplib.Resolve[db.Project](req.Ctx)

	all, err := dblib.Queries().ListDirectoriesByProject(req.Ctx, project.ID)
	if err != nil && !dblib.NoRowsErr(err) {
		return httplib.ErrInternal[schemas.DirectoryTreeResponse](err)
	}

	tree := buildTree(root, all)

	return httplib.Response[schemas.DirectoryTreeResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data:       tree,
	}
}
