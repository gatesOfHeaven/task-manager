package tasks

import (
	"net/http"
	"slices"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UpdateSprintTaskStatusEndpoint struct{}

func (UpdateSprintTaskStatusEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/status"
}
func (UpdateSprintTaskStatusEndpoint) GetMethod() string  { return http.MethodPatch }
func (UpdateSprintTaskStatusEndpoint) GetSummary() string { return "Update a sprint task's status" }

func (UpdateSprintTaskStatusEndpoint) Handle(
	req httplib.Request[sprintTaskPathParam, pkg.None, schemas.UpdateSprintTaskStatusBody, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	me := httplib.Resolve[dtos.UserDTO](req.Ctx)
	role := httplib.Resolve[db.ProjectRole](req.Ctx)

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

	meUUID := me.GetUUID()
	hasRolePermission := slices.Contains(role.TaskPermissions, db.TaskPermissionTaskUpdate)

	if !hasRolePermission {
		isCreator := task.CreatedBy == meUUID
		if !isCreator {
			assignees, err := q.ListTaskAssignees(req.Ctx, task.ID)
			if err != nil {
				return httplib.ErrInternal[schemas.TaskResponse](err)
			}
			isAssignee := false
			for _, a := range assignees {
				if a.ID == meUUID {
					isAssignee = true
					break
				}
			}
			if !isAssignee {
				return httplib.ErrForbidden[schemas.TaskResponse]("Only the task creator, an assignee, or a user with task:update permission can update the status")
			}
		}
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

	err = q.UpdateTaskStatus(req.Ctx, db.UpdateTaskStatusParams{
		ID:     task.ID,
		User:   httplib.Resolve[db.User](req.Ctx).ID,
		Status: statusID,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.TaskResponse](err)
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
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task status updated"},
		Data: schemas.TaskResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			ShortId:     buildShortId(project.Code, task.TaskNumber),
			Title:       task.Title,
			Status:      statusID,
			Description: schemas.TruncateDesc(task.Description),
			CreatedBy:   task.CreatedBy,
			TagID:       task.TagID,
			Assignees:   assignees,
		},
	}
}
