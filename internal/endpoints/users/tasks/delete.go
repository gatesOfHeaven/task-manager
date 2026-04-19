package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeletePersonalTaskEndpoint struct{}

func (DeletePersonalTaskEndpoint) GetPath() string    { return "/api/v1/users/me/tasks/{taskId}" }
func (DeletePersonalTaskEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeletePersonalTaskEndpoint) GetSummary() string { return "Delete a personal task" }

func (DeletePersonalTaskEndpoint) Handle(
	req httplib.Request[schemas.PersonalTaskPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid task ID")
	}

	q := dblib.Queries()

	existing, err := q.GetTaskByID(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskResponse]("Task not found")
		}
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}
	if existing.CreatedBy != me.ID {
		return httplib.ErrForbidden[schemas.TaskResponse]("You do not own this task")
	}

	deleted, err := q.DeleteTask(req.Ctx, taskID)
	if err != nil {
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}

	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task deleted"},
		Data:       taskResponse(deleted),
	}
}
