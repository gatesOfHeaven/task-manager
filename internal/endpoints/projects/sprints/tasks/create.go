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

type CreateSprintTaskEndpoint struct{}

func (CreateSprintTaskEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks"
}
func (CreateSprintTaskEndpoint) GetMethod() string  { return "POST" }
func (CreateSprintTaskEndpoint) GetSummary() string { return "Create a task in a sprint" }

func (CreateSprintTaskEndpoint) Handle(
	req httplib.Request[schemas.SprintPathParams, pkg.None, schemas.CreateSprintTaskBody, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	sprintID, err := conv.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid sprintId"}}
	}
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid projectId"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	statusID, err := conv.ParseUUID(req.Body.StatusID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid status_id"}}
	}

	parentID := conv.NullUUID(req.Body.ParentID)
	if req.Body.ParentID != "" && !parentID.Valid {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid parent_id"}}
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
		if p == db.TaskPermissionTaskCreate {
			allowed = true
			break
		}
	}
	if !allowed {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Insufficient permissions"}}
	}

	task, err := q.CreateTask(ctx, db.CreateTaskParams{
		Sprint:      sprintID,
		Parent:      parentID,
		CreatedBy:   callerID,
		Title:       req.Body.Title,
		Status:      statusID,
		Description: conv.NullText(req.Body.Description),
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create sprint task")
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task created"},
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
