package snapshots

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListSnapshotsEndpoint struct{}

func (ListSnapshotsEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/files/{fileId}/snapshots"
}
func (ListSnapshotsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListSnapshotsEndpoint) GetSummary() string { return "List snapshots for a documentation file" }

func (e ListSnapshotsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.SnapshotResponse] {
	file := httplib.Resolve[db.DocFile](req.Ctx)

	items, err := dblib.Queries().ListSnapshotsByFile(req.Ctx, file.ID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return e.successResponse([]db.DocFileSnapshot{})
		}
		return httplib.ErrInternal[[]schemas.SnapshotResponse](err)
	}

	return e.successResponse(items)
}

func (ListSnapshotsEndpoint) successResponse(items []db.DocFileSnapshot) httplib.Response[[]schemas.SnapshotResponse] {
	result := make([]schemas.SnapshotResponse, 0, len(items))
	for _, s := range items {
		result = append(result, toSnapshotResponse(s))
	}
	return httplib.Response[[]schemas.SnapshotResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Snapshots retrieved"},
		Data:       result,
	}
}
