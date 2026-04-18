package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type sprintTaskPathParam struct {
	SprintID string `path:"sprintId" validate:"required,uuid"`
	TaskID   string `path:"taskId"   validate:"required,uuid"`
}

type UpdateSprintTaskEndpoint struct{}

func (UpdateSprintTaskEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}"
}
func (UpdateSprintTaskEndpoint) GetMethod() string  { return http.MethodPut }
func (UpdateSprintTaskEndpoint) GetSummary() string { return "Update a task in a sprint" }

func (UpdateSprintTaskEndpoint) Handle(
	req httplib.Request[sprintTaskPathParam, pkg.None, schemas.UpdateSprintTaskBody, pkg.None],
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

	existing, err := q.GetTaskByID(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskResponse]("Task not found")
		}
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}
	if existing.Sprint != sprintID {
		return httplib.ErrNotFound[schemas.TaskResponse]("Task not found")
	}

	params := db.UpdateTaskParams{
		ID:          existing.ID,
		Title:       existing.Title,
		Description: existing.Description,
		Status:      existing.Status,
		Sprint:      existing.Sprint,
		Pr:          existing.Pr,
	}
	if req.Body.Title != "" {
		params.Title = req.Body.Title
	}
	if req.Body.Description != "" {
		params.Description = dblib.NullText(req.Body.Description)
	}
	if req.Body.StatusID != "" {
		statusID, err := dblib.ParseUUID(req.Body.StatusID)
		if err != nil {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid status ID")
		}
		status, err := q.GetStatusByID(req.Ctx, statusID)
		if err != nil {
			if dblib.NoRowsErr(err) {
				return httplib.ErrUnprocessable[schemas.TaskResponse]("Status not found")
			}
			return httplib.ErrInternal[schemas.TaskResponse](err)
		}
		if !status.IsDefault && status.Organization != project.Organization {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Status must be a system default or belong to this organization")
		}
		params.Status = statusID
	}

	task, err := q.UpdateTask(req.Ctx, params)
	if err != nil {
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}

	// Replace assignees if field was provided (nil means omitted, empty slice means clear).
	assignees := []schemas.AssigneeResponse{}
	if req.Body.AssigneeIDs != nil {
		if err = q.UnassignAllFromTask(req.Ctx, task.ID); err != nil {
			return httplib.ErrInternal[schemas.TaskResponse](err)
		}
		for _, raw := range req.Body.AssigneeIDs {
			userID, err := dblib.ParseUUID(raw)
			if err != nil {
				return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid assignee ID: " + raw)
			}
			if _, err = q.AssignTask(req.Ctx, db.AssignTaskParams{TaskID: task.ID, UserID: userID}); err != nil {
				return httplib.ErrInternal[schemas.TaskResponse](err)
			}
		}
	}
	dbAssignees, err := q.ListTaskAssignees(req.Ctx, task.ID)
	if err == nil {
		assignees = make([]schemas.AssigneeResponse, len(dbAssignees))
		for i, u := range dbAssignees {
			assignees[i] = schemas.AssigneeResponse{ID: u.ID, Name: u.Name}
		}
	}

	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task updated"},
		Data: schemas.TaskResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			Parent:      task.Parent,
			Title:       task.Title,
			Status:      task.Status,
			Description: task.Description,
			CreatedBy:   task.CreatedBy,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   task.UpdatedAt,
			Assignees:   assignees,
		},
	}
}
