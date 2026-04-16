package sprints

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type CreateSprintEndpoint struct{}

func (CreateSprintEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints" }
func (CreateSprintEndpoint) GetMethod() string  { return "POST" }
func (CreateSprintEndpoint) GetSummary() string { return "Create a sprint" }

func (CreateSprintEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, schemas.CreateSprintBody, pkg.None],
) httplib.Response[schemas.SprintResponse] {
	ctx := context.Background()

	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid project ID"}}
	}

	parsedStart, err := time.Parse("2006-01-02", req.Body.StartDate)
	if err != nil {
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid start_date, expected format: YYYY-MM-DD"}}
	}
	parsedEnd, err := time.Parse("2006-01-02", req.Body.EndDate)
	if err != nil {
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid end_date, expected format: YYYY-MM-DD"}}
	}

	var startDate, endDate pgtype.Timestamptz
	if err := startDate.Scan(parsedStart); err != nil {
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid start_date"}}
	}
	if err := endDate.Scan(parsedEnd); err != nil {
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid end_date"}}
	}

	sprint, err := req.Db().CreateSprint(ctx, db.CreateSprintParams{
		Project:     projectID,
		Name:        req.Body.Name,
		Description: conv.NullText(req.Body.Description),
		StartDate:   startDate,
		EndDate:     endDate,
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create sprint")
		return httplib.Response[schemas.SprintResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.SprintResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Sprint created"},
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
