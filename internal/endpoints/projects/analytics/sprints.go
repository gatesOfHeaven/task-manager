package analytics

import (
	"net/http"
	"strconv"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type projectSprintsQueryParams struct {
	SprintID string `query:"sprintId"`
	Limit    string `query:"limit"`
	Offset   string `query:"offset"`
}

type ProjectSprintsEndpoint struct{}

func (ProjectSprintsEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/analytics/sprints"
}
func (ProjectSprintsEndpoint) GetMethod() string  { return http.MethodGet }
func (ProjectSprintsEndpoint) GetSummary() string { return "Get project sprint metrics" }

func (ProjectSprintsEndpoint) Handle(
	req httplib.Request[pkg.None, projectSprintsQueryParams, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectSprintsResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	q := req.QueryParams

	limit := int32(10)
	offset := int32(0)
	if q.Limit != "" {
		l, err := strconv.ParseInt(q.Limit, 10, 32)
		if err != nil || l < 0 || l > 50 {
			return httplib.ErrBadRequest[schemas.ProjectSprintsResponse]("INVALID_PAGINATION")
		}
		limit = int32(l)
	}
	if q.Offset != "" {
		o, err := strconv.ParseInt(q.Offset, 10, 32)
		if err != nil || o < 0 {
			return httplib.ErrBadRequest[schemas.ProjectSprintsResponse]("INVALID_PAGINATION")
		}
		offset = int32(o)
	}

	var sprintID db.GetProjectSprintMetricsParams
	sprintID.Project = project.ID
	sprintID.Limit = limit
	sprintID.Offset = offset

	if q.SprintID != "" {
		sid, err := dblib.ParseUUID(q.SprintID)
		if err != nil {
			return httplib.ErrBadRequest[schemas.ProjectSprintsResponse]("SPRINT_NOT_FOUND")
		}
		sprintID.Column2 = sid
	}

	rows, err := dblib.Queries().GetProjectSprintMetrics(req.Ctx, sprintID)
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectSprintsResponse](err)
	}

	if q.SprintID != "" && len(rows) == 0 {
		return httplib.ErrNotFound[schemas.ProjectSprintsResponse]("SPRINT_NOT_FOUND")
	}

	var total int64
	sprints := make([]schemas.ProjectSprintItem, 0, len(rows))
	for _, r := range rows {
		if total == 0 {
			total = r.TotalCount
		}
		sprints = append(sprints, schemas.ProjectSprintItem{
			ID:         r.ID,
			Name:       r.Name,
			StartDate:  r.StartDate,
			EndDate:    r.EndDate,
			TasksCount: r.TasksCount,
		})
	}

	return httplib.Response[schemas.ProjectSprintsResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "SUCCESS", Text: "Sprint metrics fetched successfully"},
		Data: schemas.ProjectSprintsResponse{
			Total:   total,
			Sprints: sprints,
		},
	}
}
