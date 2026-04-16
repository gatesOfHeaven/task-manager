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

type ListSubtasksEndpoint struct{}

func (ListSubtasksEndpoint) GetPath() string    { return "/api/v1/tasks/{taskId}/subtasks" }
func (ListSubtasksEndpoint) GetMethod() string  { return "GET" }
func (ListSubtasksEndpoint) GetSummary() string { return "List subtasks of a task" }

func (ListSubtasksEndpoint) Handle(
	req httplib.Request[schemas.TaskPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	taskID, err := conv.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()
	parent, err := q.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
		}
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	perm := checkTaskRead(ctx, q, parent, callerID)
	if !perm.Allowed {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: perm.StatusCode, Message: httplib.ResponseMessage{Code: perm.Code, Text: perm.Message}}
	}

	rows, err := q.ListSubtasks(ctx, taskID)
	if err != nil {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.TaskResponse, len(rows))
	for i, t := range rows {
		result[i] = schemas.TaskResponse{
			ID:          t.ID,
			Sprint:      t.Sprint,
			Parent:      t.Parent,
			CreatedBy:   t.CreatedBy,
			Title:       t.Title,
			Status:      t.Status,
			Description: t.Description,
			Pr:          t.Pr,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
	}

	return httplib.Response[[]schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Subtasks retrieved"},
		Data:       result,
	}
}
