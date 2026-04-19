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

type UpdateSprintEndpoint struct{}

func (UpdateSprintEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}"
}
func (UpdateSprintEndpoint) GetMethod() string  { return http.MethodPut }
func (UpdateSprintEndpoint) GetSummary() string { return "Update a sprint" }

func (UpdateSprintEndpoint) Handle(
	req httplib.Request[schemas.SprintPathParams, pkg.None, schemas.UpdateSprintBody, pkg.None],
) httplib.Response[schemas.SprintResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)

	sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.SprintResponse]("Invalid sprint ID")
	}

	q := dblib.Queries()

	sprint, err := q.GetSprintByID(req.Ctx, sprintID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.SprintResponse]("Sprint not found")
		}
		return httplib.ErrInternal[schemas.SprintResponse](err)
	}

	if sprint.Project != project.ID {
		return httplib.ErrNotFound[schemas.SprintResponse]("Sprint not found")
	}

	name := sprint.Name
	if req.Body.Name != "" {
		name = req.Body.Name
	}
	description := sprint.Description
	if req.Body.Description != "" {
		description = dblib.NullText(req.Body.Description)
	}
	pgStart := sprint.StartDate
	pgEnd := sprint.EndDate

	if req.Body.StartDate != "" || req.Body.EndDate != "" {
		startDate := pgStart.Time
		endDate := pgEnd.Time

		if req.Body.StartDate != "" {
			startDate, err = time.Parse("2006-01-02", req.Body.StartDate)
			if err != nil {
				return httplib.ErrUnprocessable[schemas.SprintResponse]("Invalid start_date format, expected YYYY-MM-DD")
			}
		}
		if req.Body.EndDate != "" {
			endDate, err = time.Parse("2006-01-02", req.Body.EndDate)
			if err != nil {
				return httplib.ErrUnprocessable[schemas.SprintResponse]("Invalid end_date format, expected YYYY-MM-DD")
			}
		}

		if !startDate.Before(endDate) {
			return httplib.ErrUnprocessable[schemas.SprintResponse]("start_date must be before end_date")
		}

		pgStart = pgtype.Timestamptz{Time: startDate, Valid: true}
		pgEnd = pgtype.Timestamptz{Time: endDate, Valid: true}

		// CheckSprintOverlap params: Project=$1, ID=$2 (exclude self), EndDate=$3 (pass start), StartDate=$4 (pass end)
		count, err := q.CheckSprintOverlap(req.Ctx, db.CheckSprintOverlapParams{
			Project:   project.ID,
			ID:        sprintID,
			EndDate:   pgStart,
			StartDate: pgEnd,
		})
		if err != nil {
			return httplib.ErrInternal[schemas.SprintResponse](err)
		}
		if count > 0 {
			return httplib.ErrUnprocessable[schemas.SprintResponse]("Sprint dates overlap with an existing sprint")
		}
	}

	updated, err := q.UpdateSprint(req.Ctx, db.UpdateSprintParams{
		ID:          sprintID,
		Name:        name,
		Description: description,
		StartDate:   pgStart,
		EndDate:     pgEnd,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.SprintResponse](err)
	}

	return httplib.Response[schemas.SprintResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Sprint updated"},
		Data:       sprintToResponse(updated),
	}
}
