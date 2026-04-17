package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type sprintPathParam struct {
	SprintID string `path:"sprintId" validate:"required,uuid"`
}

type CreateSprintTaskEndpoint struct{}

func (CreateSprintTaskEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks"
}
func (CreateSprintTaskEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateSprintTaskEndpoint) GetSummary() string { return "Create a task in a sprint" }

func (CreateSprintTaskEndpoint) Handle(
	req httplib.Request[sprintPathParam, pkg.None, schemas.CreateSprintTaskBody, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	me := httplib.Resolve[dtos.UserDTO](req.Ctx)

	sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid sprint ID")
	}

	q := dblib.Queries()

	sprint, err := q.GetSprintByID(req.Ctx, sprintID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskResponse]("Sprint not found")
		}
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}

	if sprint.Project != project.ID {
		return httplib.ErrNotFound[schemas.TaskResponse]("Sprint not found")
	}

	statusID, err := dblib.ParseUUID(req.Body.StatusID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid status ID")
	}

	var parentID pgtype.UUID
	if req.Body.ParentID != "" {
		if parentID, err = dblib.ParseUUID(req.Body.ParentID); err != nil {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid parent ID")
		}
	}

	task, err := q.CreateTask(req.Ctx, db.CreateTaskParams{
		Sprint:      sprintID,
		Parent:      parentID,
		CreatedBy:   me.GetUUID(),
		Title:       req.Body.Title,
		Status:      statusID,
		Description: dblib.NullText(req.Body.Description),
	})
	if err != nil {
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}

	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task created"},
		Data: schemas.TaskResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			Parent:      task.Parent,
			Title:       task.Title,
			Status:      task.Status,
			Description: task.Description,
			CreatedBy:   task.CreatedBy,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   task.UpdatedAt,
		},
	}
}
