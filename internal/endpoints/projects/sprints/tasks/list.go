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

	"github.com/jackc/pgx/v5"
)

type ListSprintTasksEndpoint struct{}

func (ListSprintTasksEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks"
}
func (ListSprintTasksEndpoint) GetMethod() string  { return "GET" }
func (ListSprintTasksEndpoint) GetSummary() string { return "List tasks in a sprint" }

func (ListSprintTasksEndpoint) Handle(
	req httplib.Request[schemas.SprintPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	sprintID, err := conv.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid sprintId"}}
	}
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid projectId"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()

	sprint, err := q.GetSprintByID(ctx, sprintID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
		}
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	if sprint.Project != projectID {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Sprint not found"}}
	}

	member, err := q.GetProjectMember(ctx, db.GetProjectMemberParams{
		Project: projectID,
		User:    callerID,
	})
	if err != nil {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Not a project member"}}
	}
	role, err := q.GetProjectRoleByID(ctx, member.Role)
	if err != nil {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	allowed := false
	for _, p := range role.TaskPermissions {
		if p == db.TaskPermissionTaskRead {
			allowed = true
			break
		}
	}
	if !allowed {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Insufficient permissions"}}
	}

	rows, err := q.ListTasksBySprint(ctx, sprintID)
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
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tasks retrieved"},
		Data:       result,
	}
}
