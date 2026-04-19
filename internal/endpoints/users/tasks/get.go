package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type GetPersonalTaskEndpoint struct{}

func (GetPersonalTaskEndpoint) GetPath() string    { return "/api/v1/users/me/tasks/{taskId}" }
func (GetPersonalTaskEndpoint) GetMethod() string  { return http.MethodGet }
func (GetPersonalTaskEndpoint) GetSummary() string { return "Get a personal task" }

func (GetPersonalTaskEndpoint) Handle(
	req httplib.Request[schemas.PersonalTaskPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid task ID")
	}

	q := dblib.Queries()

	task, err := q.GetTaskByID(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskResponse]("Task not found")
		}
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}
	if task.CreatedBy != me.ID {
		return httplib.ErrForbidden[schemas.TaskResponse]("You do not own this task")
	}

	assignees := []schemas.AssigneeResponse{}
	dbAssignees, err := q.ListTaskAssignees(req.Ctx, task.ID)
	if err == nil {
		assignees = make([]schemas.AssigneeResponse, len(dbAssignees))
		for i, u := range dbAssignees {
			assignees[i] = schemas.AssigneeResponse{ID: u.ID, Name: u.Name}
		}
	}

	resp := taskResponse(task)
	resp.Assignees = assignees
	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task retrieved"},
		Data:       resp,
	}
}
