package tasks

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"

	"github.com/jackc/pgx/v5"
)

type UpdateTaskEndpoint struct{}

func (UpdateTaskEndpoint) GetPath() string    { return "/api/v1/tasks/{taskId}" }
func (UpdateTaskEndpoint) GetMethod() string  { return "PUT" }
func (UpdateTaskEndpoint) GetSummary() string { return "Update a task" }

func (UpdateTaskEndpoint) Handle(
	req httplib.Request[schemas.TaskPathParams, pkg.None, schemas.UpdateTaskBody, pkg.None],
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
	existing, err := q.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
		}
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	perm := checkTaskPerm(ctx, q, existing, callerID, db.TaskPermissionTaskUpdate)
	if !perm.Allowed {
		return httplib.Response[schemas.TaskResponse]{StatusCode: perm.StatusCode, Message: httplib.ResponseMessage{Code: perm.Code, Text: perm.Message}}
	}

	params := db.UpdateTaskParams{
		ID:          taskID,
		Title:       existing.Title,
		Description: existing.Description,
		Status:      existing.Status,
		Sprint:      existing.Sprint,
		Pr:          existing.Pr,
	}
	if req.Body.Title != "" {
		params.Title = req.Body.Title
	}
	if req.Body.Description != "" {
		params.Description = conv.NullText(req.Body.Description)
	}
	if req.Body.StatusID != "" {
		sid, err := conv.ParseUUID(req.Body.StatusID)
		if err != nil {
			return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid status_id"}}
		}
		params.Status = sid
	}
	if req.Body.SprintID != "" {
		params.Sprint = conv.NullUUID(req.Body.SprintID)
	}
	if req.Body.PrID != "" {
		params.Pr = conv.NullUUID(req.Body.PrID)
	}

	task, err := q.UpdateTask(ctx, params)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("update task")
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task updated"},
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
