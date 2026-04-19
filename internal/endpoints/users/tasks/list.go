package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListPersonalTasksEndpoint struct{}

func (ListPersonalTasksEndpoint) GetPath() string    { return "/api/v1/users/me/tasks" }
func (ListPersonalTasksEndpoint) GetMethod() string  { return http.MethodGet }
func (ListPersonalTasksEndpoint) GetSummary() string { return "List tasks created by or assigned to me" }

func (ListPersonalTasksEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	dbTasks, err := dblib.Queries().ListMyTasks(req.Ctx, me.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.TaskResponse](err)
	}

	response := make([]schemas.TaskResponse, len(dbTasks))
	for i, t := range dbTasks {
		response[i] = taskRowResponse(t)
	}

	return httplib.Response[[]schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tasks retrieved"},
		Data:       response,
	}
}
