package directories

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UpdateDirectoryEndpoint struct{}

func (UpdateDirectoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/directories/{dirId}"
}
func (UpdateDirectoryEndpoint) GetMethod() string  { return http.MethodPut }
func (UpdateDirectoryEndpoint) GetSummary() string { return "Update a documentation directory" }

func (UpdateDirectoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.UpdateDirectoryBody, pkg.None],
) httplib.Response[schemas.DirectoryResponse] {
	existing := httplib.Resolve[db.DocDirectory](req.Ctx)

	name := existing.Name
	if req.Body.Name != nil {
		name = *req.Body.Name
	}

	parent := existing.Parent
	if req.Body.ParentID != nil {
		parsedParent, err := dblib.ParseUUID(*req.Body.ParentID)
		if err != nil {
			return httplib.ErrBadRequest[schemas.DirectoryResponse]("Invalid parentId")
		}
		parent = parsedParent
	}

	dir, err := dblib.Queries().UpdateDirectory(req.Ctx, db.UpdateDirectoryParams{
		ID:     existing.ID,
		Name:   name,
		Parent: parent,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.DirectoryResponse](err)
	}

	return httplib.Response[schemas.DirectoryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Directory updated"},
		Data:       toDirectoryResponse(dir),
	}
}
