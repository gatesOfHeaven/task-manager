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
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.TaskDetailResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)

	q := dblib.Queries()
	result, err := q.GetTaskWithAuthor(req.Ctx, httplib.Resolve[db.Task](req.Ctx).ID)
	if err != nil {
		return httplib.ErrInternal[schemas.TaskDetailResponse](err)
	}

	assignees := []schemas.TaskUserResponse{}
	dbAssignees, err := q.ListTaskAssignees(req.Ctx, result.Task.ID)
	if err == nil {
		assignees = make([]schemas.TaskUserResponse, len(dbAssignees))
		for i, u := range dbAssignees {
			assignees[i] = schemas.TaskUserResponse{ID: u.ID, Name: u.Name}
		}
	}

	task := result.Task
	return httplib.Response[schemas.TaskDetailResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task retrieved"},
		Data: schemas.TaskDetailResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			ShortId:     buildShortId(project.Code, task.TaskNumber),
			Parent:      task.Parent,
			Title:       task.Title,
			Status:      task.Status,
			Description: task.Description.String,
			CreatedBy:   task.CreatedBy,
			TagID:       task.TagID,
			StartDate:   task.StartDate,
			EndDate:     task.EndDate,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   task.UpdatedAt,
			Author:      schemas.TaskUserResponse{ID: result.User.ID, Name: result.User.Name},
			Assignees:   assignees,
		},
	}
}
