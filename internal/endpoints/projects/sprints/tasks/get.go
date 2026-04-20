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
) httplib.Response[schemas.TaskDetailResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)

	sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskDetailResponse]("Invalid sprint ID")
	}
	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskDetailResponse]("Invalid task ID")
	}

	q := dblib.Queries()

	sprint, err := q.GetSprintByID(req.Ctx, sprintID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskDetailResponse]("Sprint not found")
		}
		return httplib.ErrInternal[schemas.TaskDetailResponse](err)
	}
	if sprint.Project != project.ID {
		return httplib.ErrNotFound[schemas.TaskDetailResponse]("Sprint not found")
	}

	task, err := q.GetTaskByID(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskDetailResponse]("Task not found")
		}
		return httplib.ErrInternal[schemas.TaskDetailResponse](err)
	}
	if task.Sprint != sprintID {
		return httplib.ErrNotFound[schemas.TaskDetailResponse]("Task not found")
	}

	assignees := []schemas.AssigneeResponse{}
	dbAssignees, err := q.ListTaskAssignees(req.Ctx, task.ID)
	if err == nil {
		assignees = make([]schemas.AssigneeResponse, len(dbAssignees))
		for i, u := range dbAssignees {
			assignees[i] = schemas.AssigneeResponse{ID: u.ID, Name: u.Name}
		}
	}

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
			Assignees:   assignees,
		},
	}
}
