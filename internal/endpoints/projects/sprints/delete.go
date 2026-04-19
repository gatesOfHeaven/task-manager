package sprints

import (
	"net/http"

	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteSprintEndpoint struct{}

func (DeleteSprintEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}"
}
func (DeleteSprintEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeleteSprintEndpoint) GetSummary() string { return "Delete a sprint" }

func (DeleteSprintEndpoint) Handle(
	req httplib.Request[schemas.SprintPathParams, pkg.None, pkg.None, pkg.None],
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

	deleted, err := q.DeleteSprint(req.Ctx, sprintID)
	if err != nil {
		return httplib.ErrInternal[schemas.SprintResponse](err)
	}

	return httplib.Response[schemas.SprintResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Sprint deleted"},
		Data:       sprintToResponse(deleted),
	}
}
