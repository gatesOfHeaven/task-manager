package snapshots

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type RestoreSnapshotEndpoint struct{}

func (RestoreSnapshotEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/files/{fileId}/snapshots/{snapshotId}/restore"
}
func (RestoreSnapshotEndpoint) GetMethod() string  { return http.MethodPost }
func (RestoreSnapshotEndpoint) GetSummary() string { return "Restore a documentation file to a snapshot" }

func (RestoreSnapshotEndpoint) Handle(
	req httplib.Request[snapshotPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.FileResponse] {
	file := httplib.Resolve[db.DocFile](req.Ctx)
	user := httplib.Resolve[db.User](req.Ctx)

	snapshotID, err := dblib.ParseUUID(req.PathParams.SnapshotID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.FileResponse]("Invalid snapshot ID")
	}

	snapshot, err := dblib.Queries().GetSnapshotByID(req.Ctx, db.GetSnapshotByIDParams{
		ID:   snapshotID,
		File: file.ID,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.FileResponse]("Snapshot not found")
		}
		return httplib.ErrInternal[schemas.FileResponse](err)
	}

	restored, err := dblib.Transaction(req.Ctx, "Restore Snapshot", func(q *db.Queries) (db.DocFile, error) {
		f, err := q.UpdateFile(req.Ctx, db.UpdateFileParams{
			ID:      file.ID,
			Name:    file.Name,
			Content: snapshot.Content,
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
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "File restored"},
		Data:       toFileResponse(restored),
	}
}

func toFileResponse(f db.DocFile) schemas.FileResponse {
	return schemas.FileResponse{
		ID:          f.ID,
		DirectoryID: f.Directory,
		Name:        f.Name,
		Content:     f.Content,
		CreatedBy:   f.CreatedBy,
		CreatedAt:   f.CreatedAt,
		UpdatedAt:   f.UpdatedAt,
	}
}
