package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListSprintTasksEndpoint struct{}

func (ListSprintTasksEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks"
}
func (ListSprintTasksEndpoint) GetMethod() string  { return http.MethodGet }
func (ListSprintTasksEndpoint) GetSummary() string { return "List tasks in a sprint" }

func (ListSprintTasksEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskResponse] {
	sprint := httplib.Resolve[db.Sprint](req.Ctx)
	project := httplib.Resolve[db.Project](req.Ctx)

	tasks, err := dblib.Queries().ListTasksBySprint(req.Ctx, sprint.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.TaskResponse](err)
	}

	response := make([]schemas.TaskResponse, len(tasks))
	for i, task := range tasks {
		response[i] = schemas.TaskResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			ShortId:     buildShortId(project.Code, task.TaskNumber),
			Title:       task.Title,
			Status:      task.Status,
			Description: schemas.TruncateDesc(task.Description),
			CreatedBy:   task.CreatedBy,
			TagID:       task.TagID,
			Assignees:   unmarshalSprintAssignees(task.Assignees),
		}
	}

	return httplib.Response[[]schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tasks retrieved"},
		Data:       response,
	}
}
