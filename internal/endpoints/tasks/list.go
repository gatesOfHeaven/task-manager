package tasks

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type ListMyTasksEndpoint struct{}

func (ListMyTasksEndpoint) GetPath() string    { return "/api/v1/tasks" }
func (ListMyTasksEndpoint) GetMethod() string  { return "GET" }
func (ListMyTasksEndpoint) GetSummary() string { return "List my tasks (created + assigned)" }

func (ListMyTasksEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[[]schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	rows, err := req.Db().ListMyTasks(ctx, callerID)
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
