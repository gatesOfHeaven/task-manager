package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)


type UpdatePersonalTaskEndpoint struct{}

func (UpdatePersonalTaskEndpoint) GetPath() string    { return "/api/v1/users/me/tasks/{taskId}" }
func (UpdatePersonalTaskEndpoint) GetMethod() string  { return http.MethodPatch }
func (UpdatePersonalTaskEndpoint) GetSummary() string { return "Update a personal task" }

func (UpdatePersonalTaskEndpoint) Handle(
	req httplib.Request[schemas.PersonalTaskPathParams, pkg.None, schemas.UpdatePersonalTaskBody, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid task ID")
	}

	q := dblib.Queries()

	existing, err := q.GetTaskByID(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TaskResponse]("Task not found")
		}
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}
	if existing.CreatedBy != me.ID {
		return httplib.ErrForbidden[schemas.TaskResponse]("You do not own this task")
	}

	params := db.UpdatePersonalTaskParams{
		ID:          existing.ID,
		Title:       existing.Title,
		Description: existing.Description,
		Status:      existing.Status,
		TagID:       existing.TagID,
		StartDate:   existing.StartDate,
		EndDate:     existing.EndDate,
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
		if !status.IsDefault && status.CreatedBy != me.ID {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Status must be a system default or owned by you")
		}
		params.Status = statusID
	}
	if req.Body.TagID != "" {
		tagID, err := dblib.ParseUUID(req.Body.TagID)
		if err != nil {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid tag ID")
		}
		params.TagID = tagID
	}
	if req.Body.StartDate != "" {
		startDate, err := dblib.ParseDate(req.Body.StartDate)
		if err != nil {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid start date, expected YYYY-MM-DD")
		}
		params.StartDate = startDate
	}
	if req.Body.EndDate != "" {
		endDate, err := dblib.ParseDate(req.Body.EndDate)
		if err != nil {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid end date, expected YYYY-MM-DD")
		}
		params.EndDate = endDate
	}

	task, err := q.UpdatePersonalTask(req.Ctx, params)
	if err != nil {
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}

	// Replace assignees if field was provided.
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

	assignees := []schemas.AssigneeResponse{}
	dbAssignees, err := q.ListTaskAssignees(req.Ctx, task.ID)
	if err == nil {
		assignees = make([]schemas.AssigneeResponse, len(dbAssignees))
		for i, u := range dbAssignees {
			assignees[i] = schemas.AssigneeResponse{ID: u.ID, Name: u.Name}
		}
	}

	resp := taskResponse(task)
	resp.Assignees = assignees
	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task updated"},
		Data:       resp,
	}
}
