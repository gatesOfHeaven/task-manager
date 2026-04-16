package sprinttasks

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

type UpdateSprintTaskEndpoint struct{}

func (UpdateSprintTaskEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}"
}
func (UpdateSprintTaskEndpoint) GetMethod() string  { return "PUT" }
func (UpdateSprintTaskEndpoint) GetSummary() string { return "Update a task in a sprint" }

func (UpdateSprintTaskEndpoint) Handle(
	req httplib.Request[schemas.SprintTaskPathParams, pkg.None, schemas.UpdateSprintTaskBody, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	sprintID, err := conv.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid sprintId"}}
	}
	taskID, err := conv.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid taskId"}}
	}
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid projectId"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()

	sprint, err := q.GetSprintByID(ctx, sprintID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
		}
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	if sprint.Project != projectID {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
	}

	existing, err := q.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
		}
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	if existing.Sprint != sprintID {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found in this sprint"}}
	}

	member, err := q.GetProjectMember(ctx, db.GetProjectMemberParams{
		Project: projectID,
		User:    callerID,
	})
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Not a project member"}}
	}
	role, err := q.GetProjectRoleByID(ctx, member.Role)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	allowed := false
	for _, p := range role.TaskPermissions {
		if p == db.TaskPermissionTaskUpdate {
			allowed = true
			break
		}
	}
	if !allowed {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Insufficient permissions"}}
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

	task, err := q.UpdateTask(ctx, params)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("update sprint task")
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
