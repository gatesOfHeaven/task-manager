package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type CreatePersonalTaskEndpoint struct{}

func (CreatePersonalTaskEndpoint) GetPath() string    { return "/api/v1/users/me/tasks" }
func (CreatePersonalTaskEndpoint) GetMethod() string  { return http.MethodPost }
func (CreatePersonalTaskEndpoint) GetSummary() string { return "Create a personal task" }

func (CreatePersonalTaskEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreatePersonalTaskBody, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	statusID, err := dblib.ParseUUID(req.Body.StatusID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid status ID")
	}

	q := dblib.Queries()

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

	var parentID pgtype.UUID
	if req.Body.ParentID != "" {
		if parentID, err = dblib.ParseUUID(req.Body.ParentID); err != nil {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid parent ID")
		}
	}

	var tagID pgtype.UUID
	if req.Body.TagID != "" {
		if tagID, err = dblib.ParseUUID(req.Body.TagID); err != nil {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid tag ID")
		}
	}

	startDate, err := dblib.ParseDate(req.Body.StartDate)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid start date, expected YYYY-MM-DD")
	}
	endDate, err := dblib.ParseDate(req.Body.EndDate)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid end date, expected YYYY-MM-DD")
	}

	task, err := q.CreatePersonalTask(req.Ctx, db.CreatePersonalTaskParams{
		Parent:      parentID,
		CreatedBy:   me.ID,
		Title:       req.Body.Title,
		Status:      statusID,
		Description: dblib.NullText(req.Body.Description),
		TagID:       tagID,
		StartDate:   startDate,
		EndDate:     endDate,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}

	// Assign users if provided.
	for _, raw := range req.Body.AssigneeIDs {
		userID, err := dblib.ParseUUID(raw)
		if err != nil {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid assignee ID: " + raw)
		}
		if _, err = q.AssignTask(req.Ctx, db.AssignTaskParams{TaskID: task.ID, UserID: userID}); err != nil {
			return httplib.ErrInternal[schemas.TaskResponse](err)
		}
	}

	assignees := []schemas.AssigneeResponse{}
	if len(req.Body.AssigneeIDs) > 0 {
		dbAssignees, err := q.ListTaskAssignees(req.Ctx, task.ID)
		if err == nil {
			assignees = make([]schemas.AssigneeResponse, len(dbAssignees))
			for i, u := range dbAssignees {
				assignees[i] = schemas.AssigneeResponse{ID: u.ID, Name: u.Name}
			}
		}
	}

	resp := taskResponse(task)
	resp.Assignees = assignees
	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task created"},
		Data:       resp,
	}
}
