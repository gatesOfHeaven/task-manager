package tasks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type sprintPathParam struct {
	SprintID string `path:"sprintId" validate:"required,uuid"`
}

type CreateSprintTaskEndpoint struct{}

func (CreateSprintTaskEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks"
}
func (CreateSprintTaskEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateSprintTaskEndpoint) GetSummary() string { return "Create a task in a sprint" }

func (CreateSprintTaskEndpoint) Handle(
	req httplib.Request[sprintPathParam, pkg.None, schemas.CreateSprintTaskBody, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	me := httplib.Resolve[dtos.UserDTO](req.Ctx)

	sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid sprint ID")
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

	type taskResult struct {
		task   db.Task
		number int32
	}

	result, err := dblib.Transaction(req.Ctx, "create sprint task", func(tq *db.Queries) (taskResult, error) {
		taskNum, err := tq.IncrementProjectTaskCounter(req.Ctx, project.ID)
		if err != nil {
			return taskResult{}, err
		}

		task, err := tq.CreateTask(req.Ctx, db.CreateTaskParams{
			Sprint:      sprintID,
			Parent:      parentID,
			CreatedBy:   me.GetUUID(),
			Title:       req.Body.Title,
			Status:      statusID,
			Description: dblib.NullText(req.Body.Description),
			TagID:       tagID,
			StartDate:   startDate,
			EndDate:     endDate,
			TaskNumber:  pgtype.Int4{Int32: taskNum, Valid: true},
		})
		if err != nil {
			return taskResult{}, err
		}
		return taskResult{task: task, number: taskNum}, nil
	})
	if err != nil {
		return httplib.ErrInternal[schemas.TaskResponse](err)
	}

	task := result.task
	shortId := fmt.Sprintf("%s-%d", project.Code, result.number)

	// Assign users if provided.
	assignees := make([]schemas.AssigneeResponse, 0, len(req.Body.AssigneeIDs))
	for _, raw := range req.Body.AssigneeIDs {
		userID, err := dblib.ParseUUID(raw)
		if err != nil {
			return httplib.ErrUnprocessable[schemas.TaskResponse]("Invalid assignee ID: " + raw)
		}
		if _, err = q.AssignTask(req.Ctx, db.AssignTaskParams{TaskID: task.ID, UserID: userID}); err != nil {
			return httplib.ErrInternal[schemas.TaskResponse](err)
		}
		assignees = append(assignees, schemas.AssigneeResponse{ID: userID})
	}

	// Fetch full assignee names for the response.
	if len(assignees) > 0 {
		dbAssignees, err := q.ListTaskAssignees(req.Ctx, task.ID)
		if err == nil {
			assignees = make([]schemas.AssigneeResponse, len(dbAssignees))
			for i, u := range dbAssignees {
				assignees[i] = schemas.AssigneeResponse{ID: u.ID, Name: u.Name}
			}
		}
	}

	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task created"},
		Data: schemas.TaskResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			ShortId:     shortId,
			Title:       task.Title,
			Status:      task.Status,
			Description: schemas.TruncateDesc(task.Description),
			CreatedBy:   task.CreatedBy,
			TagID:       task.TagID,
			Assignees:   assignees,
		},
	}
}

func unmarshalSprintAssignees(raw interface{}) []schemas.AssigneeResponse {
	if raw == nil {
		return []schemas.AssigneeResponse{}
	}
	var b []byte
	switch v := raw.(type) {
	case []byte:
		b = v
	default:
		var err error
		b, err = json.Marshal(v)
		if err != nil {
			return []schemas.AssigneeResponse{}
		}
	}
	var out []schemas.AssigneeResponse
	if err := json.Unmarshal(b, &out); err != nil {
		return []schemas.AssigneeResponse{}
	}
	return out
}

func buildShortId(code string, taskNumber pgtype.Int4) string {
	if !taskNumber.Valid {
		return ""
	}
	return fmt.Sprintf("%s-%d", code, taskNumber.Int32)
}
