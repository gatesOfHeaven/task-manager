package files

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreateFileEndpoint struct{}

func (CreateFileEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/directories/{dirId}/files"
}
func (CreateFileEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateFileEndpoint) GetSummary() string { return "Create a documentation file" }

func (CreateFileEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateFileBody, pkg.None],
) httplib.Response[schemas.FileResponse] {
	dir := httplib.Resolve[db.DocDirectory](req.Ctx)
	user := httplib.Resolve[db.User](req.Ctx)

	file, err := dblib.Transaction(req.Ctx, "Create File", func(q *db.Queries) (db.DocFile, error) {
		f, err := q.CreateFile(req.Ctx, db.CreateFileParams{
			Directory: dir.ID,
			Name:      req.Body.Name,
			Content:   req.Body.Content,
			CreatedBy: user.ID,
		})
		if err != nil {
			return f, err
		}
		_, err = q.CreateSnapshot(req.Ctx, db.CreateSnapshotParams{
			File:       f.ID,
			Content:    f.Content,
			EditorID:   user.ID,
			EditorType: db.DocEditorTypeUser,
		})
		return f, err
	})
	if err != nil {
		return httplib.ErrInternal[schemas.FileResponse](err)
	}

	return httplib.Response[schemas.FileResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "File created"},
		Data:       toFileResponse(file),
	}
}
