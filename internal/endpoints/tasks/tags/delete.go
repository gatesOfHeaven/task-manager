package tasktags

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

type RemoveTagFromTaskEndpoint struct{}

func (RemoveTagFromTaskEndpoint) GetPath() string    { return "/api/v1/tasks/{taskId}/tags/{tagId}" }
func (RemoveTagFromTaskEndpoint) GetMethod() string  { return "DELETE" }
func (RemoveTagFromTaskEndpoint) GetSummary() string { return "Remove a tag from a task" }

func (RemoveTagFromTaskEndpoint) Handle(
	req httplib.Request[schemas.TaskTagPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.TaskTagResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	taskID, err := conv.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
	}
	tagID, err := conv.ParseUUID(req.PathParams.TagID)
	if err != nil {
		return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Tag not found"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()
	task, err := q.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
		}
		return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Permission: sprint task requires task:manage_tags; standalone task requires creator.
	if task.Sprint.Valid {
		sprint, err := q.GetSprintByID(ctx, task.Sprint)
		if err != nil {
			return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
		member, err := q.GetProjectMember(ctx, db.GetProjectMemberParams{
			Project: sprint.Project,
			User:    callerID,
		})
		if err != nil {
			return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Not a project member"}}
		}
		role, err := q.GetProjectRoleByID(ctx, member.Role)
		if err != nil {
			return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
		allowed := false
		for _, p := range role.TaskPermissions {
			if p == db.TaskPermissionTaskManageTags {
				allowed = true
				break
			}
		}
		if !allowed {
			return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Insufficient permissions"}}
		}
	} else if task.CreatedBy != callerID {
		return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Only the task creator can manage tags on a standalone task"}}
	}

	if err := q.RemoveTagFromTask(ctx, db.RemoveTagFromTaskParams{
		TaskID: taskID,
		TagID:  tagID,
	}); err != nil {
		loglib.Logger.Error().Err(err).Msg("remove tag from task")
		return httplib.Response[schemas.TaskTagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.TaskTagResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tag removed"},
	}
}
