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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type ListTaskAssigneesEndpoint struct{}

func (ListTaskAssigneesEndpoint) GetPath() string    { return "/api/v1/tasks/{taskId}/assignees" }
func (ListTaskAssigneesEndpoint) GetMethod() string  { return "GET" }
func (ListTaskAssigneesEndpoint) GetSummary() string { return "List task assignees" }

func (ListTaskAssigneesEndpoint) Handle(
	req httplib.Request[schemas.TaskPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskAssigneeResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	taskID, err := conv.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.Response[[]schemas.TaskAssigneeResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[[]schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()
	task, err := q.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[[]schemas.TaskAssigneeResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Task not found"}}
		}
		return httplib.Response[[]schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	if !canReadTask(ctx, q, task, callerID) {
		return httplib.Response[[]schemas.TaskAssigneeResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Access denied"}}
	}

	users, err := q.ListTaskAssignees(ctx, taskID)
	if err != nil {
		return httplib.Response[[]schemas.TaskAssigneeResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.TaskAssigneeResponse, len(users))
	for i, u := range users {
		result[i] = schemas.TaskAssigneeResponse{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.Email,
		}
	}

	return httplib.Response[[]schemas.TaskAssigneeResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Assignees retrieved"},
		Data:       result,
	}
}

// canReadTask returns true if the caller is authorized to read the task.
func canReadTask(ctx context.Context, q *db.Queries, task db.Task, callerID pgtype.UUID) bool {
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
	// Standalone task: check if caller is an assignee.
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
