package files

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListFilesEndpoint struct{}

func (ListFilesEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/docs/directories/{dirId}/files"
}
func (ListFilesEndpoint) GetMethod() string  { return http.MethodGet }
func (ListFilesEndpoint) GetSummary() string { return "List files in a documentation directory" }

func (e ListFilesEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.FileResponse] {
	dir := httplib.Resolve[db.DocDirectory](req.Ctx)

	docFiles, err := dblib.Queries().ListFilesByDirectory(req.Ctx, dir.ID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return e.successResponse([]db.DocFile{})
		}
		return httplib.ErrInternal[[]schemas.FileResponse](err)
	}

	return e.successResponse(docFiles)
}

func (ListFilesEndpoint) successResponse(docFiles []db.DocFile) httplib.Response[[]schemas.FileResponse] {
	result := make([]schemas.FileResponse, 0, len(docFiles))
	for _, f := range docFiles {
		result = append(result, toFileResponse(f))
	}
	return httplib.Response[[]schemas.FileResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Files retrieved"},
		Data:       result,
	}
}
