package tasks

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type GetTaskEndpoint struct{}

func (GetTaskEndpoint) GetPath() string    { return "/api/v1/tasks/{taskId}" }
func (GetTaskEndpoint) GetMethod() string  { return "GET" }
func (GetTaskEndpoint) GetSummary() string { return "Get a task by ID" }

func (GetTaskEndpoint) Handle(
	req httplib.Request[schemas.TaskPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	taskID, err := conv.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()
	task, err := q.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
		}
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := checkTaskRead(ctx, q, task, callerID)
	if !result.Allowed {
		return httplib.Response[schemas.TaskResponse]{StatusCode: result.StatusCode, Message: httplib.ResponseMessage{Code: result.Code, Text: result.Message}}
	}

	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data: schemas.TaskResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			Parent:      task.Parent,
			CreatedBy:   task.CreatedBy,
			Title:       task.Title,
			Status:      task.Status,
			Description: task.Description,
			Pr:          task.Pr,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   task.UpdatedAt,
		},
	}
}
