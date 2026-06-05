package files

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UpdateFileEndpoint struct{}

func (UpdateFileEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/files/{fileId}"
}
func (UpdateFileEndpoint) GetMethod() string  { return http.MethodPut }
func (UpdateFileEndpoint) GetSummary() string { return "Update a documentation file" }

func (UpdateFileEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.UpdateFileBody, pkg.None],
) httplib.Response[schemas.FileResponse] {
	existing := httplib.Resolve[db.DocFile](req.Ctx)
	user := httplib.Resolve[db.User](req.Ctx)

	name := existing.Name
	if req.Body.Name != nil {
		name = *req.Body.Name
	}
	content := existing.Content
	if req.Body.Content != nil {
		content = *req.Body.Content
	}

	editorID := user.ID
	editorType := db.DocEditorTypeUser

	if customEditorID := string(req.Ctx.Request.Header.Peek("X-Editor-Id")); customEditorID != "" {
		if customEditorType := string(req.Ctx.Request.Header.Peek("X-Editor-Type")); customEditorType == "ai" {
			parsed, err := dblib.ParseUUID(customEditorID)
			if err == nil {
				editorID = parsed
				editorType = db.DocEditorTypeAi
			}
		}
	}

	file, err := dblib.Transaction(req.Ctx, "Update File", func(q *db.Queries) (db.DocFile, error) {
		f, err := q.UpdateFile(req.Ctx, db.UpdateFileParams{
			ID:      existing.ID,
			Name:    name,
			Content: content,
		})
		if err != nil {
			return f, err
		}
		_, err = q.CreateSnapshot(req.Ctx, db.CreateSnapshotParams{
			File:       f.ID,
			Content:    f.Content,
			EditorID:   editorID,
			EditorType: editorType,
		})
		return f, err
	})
	if err != nil {
		return httplib.ErrInternal[schemas.FileResponse](err)
	}

	return httplib.Response[schemas.FileResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "File updated"},
		Data:       toFileResponse(file),
	}
}
