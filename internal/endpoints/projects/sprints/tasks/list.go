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
	req httplib.Request[sprintPathParam, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)

	sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.ErrUnprocessable[[]schemas.TaskResponse]("Invalid sprint ID")
	}

	q := dblib.Queries()

	sprint, err := q.GetSprintByID(req.Ctx, sprintID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[[]schemas.TaskResponse]("Sprint not found")
		}
		return httplib.ErrInternal[[]schemas.TaskResponse](err)
	}

	if sprint.Project != project.ID {
		return httplib.ErrNotFound[[]schemas.TaskResponse]("Sprint not found")
	}

	tasks, err := q.ListTasksBySprint(req.Ctx, sprintID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.TaskResponse](err)
	}

	response := make([]schemas.TaskResponse, len(tasks))
	for i, task := range tasks {
		response[i] = schemas.TaskResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			Parent:      task.Parent,
			Title:       task.Title,
			Status:      task.Status,
			Description: task.Description,
			CreatedBy:   task.CreatedBy,
			TagID:       task.TagID,
			StartDate:   task.StartDate,
			EndDate:     task.EndDate,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   task.UpdatedAt,
			Assignees:   unmarshalSprintAssignees(task.Assignees),
		}
	}

	return httplib.Response[[]schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tasks retrieved"},
		Data:       response,
	}
}
