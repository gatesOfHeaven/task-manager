package assignees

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

type UnassignTaskEndpoint struct{}

func (UnassignTaskEndpoint) GetPath() string    { return "/api/v1/tasks/{taskId}/assignees/{userId}" }
func (UnassignTaskEndpoint) GetMethod() string  { return "DELETE" }
func (UnassignTaskEndpoint) GetSummary() string { return "Unassign a user from a task" }

func (UnassignTaskEndpoint) Handle(
	req httplib.Request[schemas.TaskAssigneePathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.TaskAssigneeResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	taskID, err := conv.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
	}
	targetUserID, err := conv.ParseUUID(req.PathParams.UserID)
	if err != nil {
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid user ID"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()
	task, err := q.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
		}
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Permission check: same as assign.
	if task.Sprint.Valid {
		sprint, err := q.GetSprintByID(ctx, task.Sprint)
		if err != nil {
			return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
		member, err := q.GetProjectMember(ctx, db.GetProjectMemberParams{
			Project: sprint.Project,
			User:    callerID,
		})
		if err != nil {
			return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Not a project member"}}
		}
		role, err := q.GetProjectRoleByID(ctx, member.Role)
		if err != nil {
			return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
		allowed := false
		for _, p := range role.TaskPermissions {
			if p == db.TaskPermissionTaskAssign {
				allowed = true
				break
			}
		}
		if !allowed {
			return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Insufficient permissions"}}
		}
	} else if task.CreatedBy != callerID {
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Only the task creator can unassign on a standalone task"}}
	}

	if err := q.UnassignTask(ctx, db.UnassignTaskParams{
		TaskID: taskID,
		UserID: targetUserID,
	}); err != nil {
		loglib.Logger.Error().Err(err).Msg("unassign task")
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.TaskAssigneeResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "User unassigned"},
	}
}
