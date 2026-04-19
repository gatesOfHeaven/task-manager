package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type GetSprintTaskEndpoint struct{}

func (GetSprintTaskEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}"
}
func (GetSprintTaskEndpoint) GetMethod() string  { return http.MethodGet }
func (GetSprintTaskEndpoint) GetSummary() string { return "Get a task in a sprint" }

func (GetSprintTaskEndpoint) Handle(
	req httplib.Request[sprintTaskPathParam, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)

	sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid sprint ID")
	}
	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid task ID")
	}

	q := dblib.Queries()

	sprint, err := q.GetSprintByID(req.Ctx, sprintID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskResponse]("Sprint not found")
		}
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}
	if sprint.Project != project.ID {
		return httplib.ErrNotFound[schemas.TaskResponse]("Sprint not found")
	}

	task, err := q.GetTaskByID(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskResponse]("Task not found")
		}
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}
	if task.Sprint != sprintID {
		return httplib.ErrNotFound[schemas.TaskResponse]("Task not found")
	}

	assignees := []schemas.AssigneeResponse{}
	dbAssignees, err := q.ListTaskAssignees(req.Ctx, task.ID)
	if err == nil {
		assignees = make([]schemas.AssigneeResponse, len(dbAssignees))
		for i, u := range dbAssignees {
			assignees[i] = schemas.AssigneeResponse{ID: u.ID, Name: u.Name}
		}
	}

	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task retrieved"},
		Data: schemas.TaskResponse{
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
			Assignees:   assignees,
		},
	}
}
