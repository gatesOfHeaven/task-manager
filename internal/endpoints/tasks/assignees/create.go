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
	"github.com/jackc/pgx/v5/pgconn"
)

type AssignTaskEndpoint struct{}

func (AssignTaskEndpoint) GetPath() string    { return "/api/v1/tasks/{taskId}/assignees" }
func (AssignTaskEndpoint) GetMethod() string  { return "POST" }
func (AssignTaskEndpoint) GetSummary() string { return "Assign a user to a task" }

func (AssignTaskEndpoint) Handle(
	req httplib.Request[schemas.TaskPathParams, pkg.None, schemas.AssignTaskBody, pkg.None],
) httplib.Response[schemas.TaskAssigneeResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	taskID, err := conv.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	assigneeID, err := conv.ParseUUID(req.Body.UserID)
	if err != nil {
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid user_id"}}
	}

	q := req.Db()
	task, err := q.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
		}
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Permission: sprint task requires task:assign; standalone task requires creator.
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
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Only the task creator can assign on a standalone task"}}
	}

	assignee, err := q.AssignTask(ctx, db.AssignTaskParams{
		TaskID: taskID,
		UserID: assigneeID,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusConflict, Message: httplib.ResponseMessage{Code: "conflict", Text: "User already assigned to this task"}}
		}
		loglib.Logger.Error().Err(err).Msg("assign task")
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Fetch user info for response.
	user, err := q.GetUserByID(ctx, assignee.UserID)
	if err != nil {
		return httplib.Response[schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.TaskAssigneeResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "User assigned"},
		Data: schemas.TaskAssigneeResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
	}
}
