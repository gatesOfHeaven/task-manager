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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type ListTaskTagsEndpoint struct{}

func (ListTaskTagsEndpoint) GetPath() string    { return "/api/v1/tasks/{taskId}/tags" }
func (ListTaskTagsEndpoint) GetMethod() string  { return "GET" }
func (ListTaskTagsEndpoint) GetSummary() string { return "List tags on a task" }

func (ListTaskTagsEndpoint) Handle(
	req httplib.Request[schemas.TaskPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskTagResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	taskID, err := conv.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.Response[[]schemas.TaskTagResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[[]schemas.TaskTagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()
	task, err := q.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[[]schemas.TaskTagResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
		}
		return httplib.Response[[]schemas.TaskTagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	if !canAccessTask(ctx, q, task, callerID) {
		return httplib.Response[[]schemas.TaskTagResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Access denied"}}
	}

	tags, err := q.ListTagsByTask(ctx, taskID)
	if err != nil {
		return httplib.Response[[]schemas.TaskTagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.TaskTagResponse, len(tags))
	for i, t := range tags {
		result[i] = schemas.TaskTagResponse{
			ID:    t.ID,
			Name:  t.Name,
			Color: t.Color,
		}
	}

	return httplib.Response[[]schemas.TaskTagResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tags retrieved"},
		Data:       result,
	}
}

func canAccessTask(ctx context.Context, q *db.Queries, task db.Task, callerID pgtype.UUID) bool {
	if task.CreatedBy == callerID {
		return true
	}
	if task.Sprint.Valid {
		sprint, err := q.GetSprintByID(ctx, task.Sprint)
		if err != nil {
			return false
		}
		_, err = q.GetProjectMember(ctx, db.GetProjectMemberParams{
			Project: sprint.Project,
			User:    callerID,
		})
		return err == nil
	}
	assignees, err := q.ListTaskAssignees(ctx, task.ID)
	if err != nil {
		return false
	}
	for _, a := range assignees {
		if a.ID == callerID {
			return true
		}
	}
	return false
}
