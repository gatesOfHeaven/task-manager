package sprints

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type UpdateSprintEndpoint struct{}

func (UpdateSprintEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}" }
func (UpdateSprintEndpoint) GetMethod() string  { return "PUT" }
func (UpdateSprintEndpoint) GetSummary() string { return "Update a sprint" }

func (UpdateSprintEndpoint) Handle(
	req httplib.Request[schemas.SprintPathParams, pkg.None, schemas.UpdateSprintBody, pkg.None],
) httplib.Response[schemas.SprintResponse] {
	ctx := context.Background()

	sprintID, err := conv.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
	}

	q := req.Db()

	existing, err := q.GetSprintByID(ctx, sprintID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
		}
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	params := db.UpdateSprintParams{
		ID:          sprintID,
		Name:        existing.Name,
		Description: existing.Description,
		StartDate:   existing.StartDate,
		EndDate:     existing.EndDate,
	}
	if req.Body.Name != "" {
		params.Name = req.Body.Name
	}
	if req.Body.Description != "" {
		params.Description = conv.NullText(req.Body.Description)
	}
	if req.Body.StartDate != "" {
		var startDate pgtype.Timestamptz
		if err := startDate.Scan(req.Body.StartDate); err != nil {
			return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid start_date"}}
		}
		params.StartDate = startDate
	}
	if req.Body.EndDate != "" {
		var endDate pgtype.Timestamptz
		if err := endDate.Scan(req.Body.EndDate); err != nil {
			return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid end_date"}}
		}
		params.EndDate = endDate
	}

	sprint, err := q.UpdateSprint(ctx, params)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("update sprint")
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.SprintResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Sprint updated"},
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
