package sprints

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"

	"github.com/jackc/pgx/v5"
)

type DeleteSprintEndpoint struct{}

func (DeleteSprintEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}" }
func (DeleteSprintEndpoint) GetMethod() string  { return "DELETE" }
func (DeleteSprintEndpoint) GetSummary() string { return "Delete a sprint" }

func (DeleteSprintEndpoint) Handle(
	req httplib.Request[schemas.SprintPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.SprintResponse] {
	ctx := context.Background()

	sprintID, err := conv.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
	}

	sprint, err := req.Db().DeleteSprint(ctx, sprintID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
		}
		loglib.Logger.Error().Err(err).Msg("delete sprint")
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.SprintResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Sprint deleted"},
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
