package sprints

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type GetSprintEndpoint struct{}

func (GetSprintEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}" }
func (GetSprintEndpoint) GetMethod() string  { return "GET" }
func (GetSprintEndpoint) GetSummary() string { return "Get a sprint by ID" }

func (GetSprintEndpoint) Handle(
	req httplib.Request[schemas.SprintPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.SprintResponse] {
	ctx := context.Background()

	sprintID, err := conv.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
	}

	sprint, err := req.Db().GetSprintByID(ctx, sprintID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
		}
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.SprintResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data: schemas.SprintResponse{
			ID:          sprint.ID,
			Project:     sprint.Project,
			Name:        sprint.Name,
			Description: sprint.Description,
			StartDate:   sprint.StartDate,
			EndDate:     sprint.EndDate,
			CreatedAt:   sprint.CreatedAt,
			UpdatedAt:   sprint.UpdatedAt,
		},
	}
}
