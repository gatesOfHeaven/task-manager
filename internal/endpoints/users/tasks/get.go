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
) httplib.Response[schemas.TaskDetailResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskDetailResponse]("Invalid task ID")
	}

	q := dblib.Queries()

	result, err := q.GetTaskWithAuthor(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskDetailResponse]("Task not found")
		}
		return httplib.ErrInternal[schemas.TaskDetailResponse](err)
	}
	if result.Task.CreatedBy != me.ID {
		return httplib.ErrForbidden[schemas.TaskDetailResponse]("You do not own this task")
	}

	assignees := []schemas.TaskUserResponse{}
	dbAssignees, err := q.ListTaskAssignees(req.Ctx, result.Task.ID)
	if err == nil {
		assignees = make([]schemas.TaskUserResponse, len(dbAssignees))
		for i, u := range dbAssignees {
			assignees[i] = schemas.TaskUserResponse{ID: u.ID, Name: u.Name}
		}
	}

	task := result.Task
	return httplib.Response[schemas.TaskDetailResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task retrieved"},
		Data: schemas.TaskDetailResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			Parent:      task.Parent,
			Title:       task.Title,
			Status:      task.Status,
			Description: task.Description.String,
			CreatedBy:   task.CreatedBy,
			TagID:       task.TagID,
			StartDate:   task.StartDate,
			EndDate:     task.EndDate,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   task.UpdatedAt,
			Author:      schemas.TaskUserResponse{ID: me.ID, Name: me.Name},
			Assignees:   assignees,
		},
	}
}
