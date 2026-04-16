package sprints

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type ListSprintsEndpoint struct{}

func (ListSprintsEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints" }
func (ListSprintsEndpoint) GetMethod() string  { return "GET" }
func (ListSprintsEndpoint) GetSummary() string { return "List sprints for a project" }

func (ListSprintsEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, schemas.ListSprintsQueryParams, pkg.None, pkg.None],
) httplib.Response[[]schemas.SprintResponse] {
	ctx := context.Background()

	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[[]schemas.SprintResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid project ID"}}
	}

	q := req.Db()
	var sprints []schemas.SprintResponse

	if req.QueryParams.Active {
		rows, err := q.ListActiveSprintsByProject(ctx, projectID)
		if err != nil {
			return httplib.Response[[]schemas.SprintResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
		sprints = make([]schemas.SprintResponse, len(rows))
		for i, s := range rows {
			sprints[i] = schemas.SprintResponse{
				ID: s.ID, Project: s.Project, Name: s.Name,
				Description: s.Description, StartDate: s.StartDate,
				EndDate: s.EndDate, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
			}
		}
	} else {
		rows, err := q.ListSprintsByProject(ctx, projectID)
		if err != nil {
			return httplib.Response[[]schemas.SprintResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
		sprints = make([]schemas.SprintResponse, len(rows))
		for i, s := range rows {
			sprints[i] = schemas.SprintResponse{
				ID: s.ID, Project: s.Project, Name: s.Name,
				Description: s.Description, StartDate: s.StartDate,
				EndDate: s.EndDate, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
			}
		}
	}

	return httplib.Response[[]schemas.SprintResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Sprints retrieved"},
		Data:       sprints,
	}
}
