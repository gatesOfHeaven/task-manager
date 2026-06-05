package snapshots

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type GetSnapshotEndpoint struct{}

func (GetSnapshotEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/files/{fileId}/snapshots/{snapshotId}"
}
func (GetSnapshotEndpoint) GetMethod() string  { return http.MethodGet }
func (GetSnapshotEndpoint) GetSummary() string { return "Get a documentation file snapshot" }

type snapshotPathParams struct {
	OrgID      string `path:"orgId"      validate:"required,uuid"`
	ProjectID  string `path:"projectId"  validate:"required,uuid"`
	FileID     string `path:"fileId"     validate:"required,uuid"`
	SnapshotID string `path:"snapshotId" validate:"required,uuid"`
}

func (GetSnapshotEndpoint) Handle(
	req httplib.Request[snapshotPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.SnapshotResponse] {
	file := httplib.Resolve[db.DocFile](req.Ctx)

	snapshotID, err := dblib.ParseUUID(req.PathParams.SnapshotID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.SnapshotResponse]("Invalid snapshot ID")
	}

	snapshot, err := dblib.Queries().GetSnapshotByID(req.Ctx, db.GetSnapshotByIDParams{
		ID:   snapshotID,
		File: file.ID,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.SnapshotResponse]("Snapshot not found")
		}
		return httplib.ErrInternal[schemas.SnapshotResponse](err)
	}

	return httplib.Response[schemas.SnapshotResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data:       toSnapshotResponse(snapshot),
	}
}
