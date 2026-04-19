package sprints

import (
	"net/http"
	"time"

	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type createSprintPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
}

type CreateSprintEndpoint struct{}

func (CreateSprintEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints"
}
func (CreateSprintEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateSprintEndpoint) GetSummary() string { return "Create a sprint in a project" }

func (CreateSprintEndpoint) Handle(
	req httplib.Request[createSprintPathParams, pkg.None, schemas.CreateSprintBody, pkg.None],
) httplib.Response[schemas.SprintResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)

	startDate, err := time.Parse("2006-01-02", req.Body.StartDate)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.SprintResponse]("Invalid start_date format, expected YYYY-MM-DD")
	}
	endDate, err := time.Parse("2006-01-02", req.Body.EndDate)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.SprintResponse]("Invalid end_date format, expected YYYY-MM-DD")
	}
	if !startDate.Before(endDate) {
		return httplib.ErrUnprocessable[schemas.SprintResponse]("start_date must be before end_date")
	}

	pgStart := pgtype.Timestamptz{Time: startDate, Valid: true}
	pgEnd := pgtype.Timestamptz{Time: endDate, Valid: true}

	q := dblib.Queries()

	// CheckSprintOverlap params: Project=$1, ID=$2 (exclude), EndDate=$3 (pass start), StartDate=$4 (pass end)
	count, err := q.CheckSprintOverlap(req.Ctx, db.CheckSprintOverlapParams{
		Project:   project.ID,
		ID:        pgtype.UUID{},
		EndDate:   pgStart,
		StartDate: pgEnd,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.SprintResponse](err)
	}
	if count > 0 {
		return httplib.ErrUnprocessable[schemas.SprintResponse]("Sprint dates overlap with an existing sprint")
	}

	sprint, err := q.CreateSprint(req.Ctx, db.CreateSprintParams{
		Project:     project.ID,
		Name:        req.Body.Name,
		Description: dblib.NullText(req.Body.Description),
		StartDate:   pgStart,
		EndDate:     pgEnd,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.SprintResponse](err)
	}

	return httplib.Response[schemas.SprintResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Sprint created"},
		Data:       sprintToResponse(sprint),
	}
}

func sprintToResponse(s db.Sprint) schemas.SprintResponse {
	return schemas.SprintResponse{
		ID:          s.ID,
		Project:     s.Project,
		Name:        s.Name,
		Description: s.Description,
		StartDate:   s.StartDate,
		EndDate:     s.EndDate,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}
