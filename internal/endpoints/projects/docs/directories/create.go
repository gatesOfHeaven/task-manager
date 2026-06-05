package directories

import (
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgconn"
)

type CreateDirectoryEndpoint struct{}

func (CreateDirectoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/directories"
}
func (CreateDirectoryEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateDirectoryEndpoint) GetSummary() string { return "Create a documentation directory" }

func (CreateDirectoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateDirectoryBody, pkg.None],
) httplib.Response[schemas.DirectoryResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	user := httplib.Resolve[db.User](req.Ctx)

	if req.Body.ParentID == nil {
		dir, err := dblib.Queries().CreateRootDirectory(req.Ctx, db.CreateRootDirectoryParams{
			Project:   project.ID,
			Name:      req.Body.Name,
			CreatedBy: user.ID,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return httplib.ErrConflict[schemas.DirectoryResponse]("Root directory already exists for this project")
			}
			return httplib.ErrInternal[schemas.DirectoryResponse](err)
		}
		return httplib.Response[schemas.DirectoryResponse]{
			StatusCode: http.StatusCreated,
			Message:    httplib.ResponseMessage{Code: "success", Text: "Directory created"},
			Data:       toDirectoryResponse(dir),
		}
	}

	parentID, err := dblib.ParseUUID(*req.Body.ParentID)
	if err != nil {
		return httplib.ErrBadRequest[schemas.DirectoryResponse]("Invalid parentId")
	}

	_, err = dblib.Queries().GetDirectoryByID(req.Ctx, db.GetDirectoryByIDParams{
		ID:      parentID,
		Project: project.ID,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.DirectoryResponse]("Parent directory not found")
		}
		return httplib.ErrInternal[schemas.DirectoryResponse](err)
	}

	dir, err := dblib.Queries().CreateDirectory(req.Ctx, db.CreateDirectoryParams{
		Project:   project.ID,
		Parent:    parentID,
		Name:      req.Body.Name,
		CreatedBy: user.ID,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.DirectoryResponse](err)
	}

	return httplib.Response[schemas.DirectoryResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Directory created"},
		Data:       toDirectoryResponse(dir),
	}
}
