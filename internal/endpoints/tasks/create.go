package tasks

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type CreateTaskEndpoint struct{}

func (CreateTaskEndpoint) GetPath() string    { return "/api/v1/tasks" }
func (CreateTaskEndpoint) GetMethod() string  { return "POST" }
func (CreateTaskEndpoint) GetSummary() string { return "Create a task" }

func (CreateTaskEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateTaskBody, pkg.None],
) httplib.Response[schemas.TaskResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	statusID, err := conv.ParseUUID(req.Body.StatusID)
	if err != nil {
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid status_id"}}
	}

	sprintID := conv.NullUUID(req.Body.SprintID)
	parentID := conv.NullUUID(req.Body.ParentID)

	q := req.Db()

	// If sprint provided, verify caller has task:create in that sprint's project.
	if sprintID.Valid {
		sprint, err := q.GetSprintByID(ctx, sprintID)
		if err != nil {
			return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Sprint not found"}}
		}
		member, err := q.GetProjectMember(ctx, db.GetProjectMemberParams{
			Project: sprint.Project,
			User:    callerID,
		})
		if err != nil {
			return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Not a project member"}}
		}
		role, err := q.GetProjectRoleByID(ctx, member.Role)
		if err != nil {
			return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
		allowed := false
		for _, p := range role.TaskPermissions {
			if p == db.TaskPermissionTaskCreate {
				allowed = true
				break
			}
		}
		if !allowed {
			return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Insufficient permissions"}}
		}
	}

	task, err := q.CreateTask(ctx, db.CreateTaskParams{
		Sprint:      sprintID,
		Parent:      parentID,
		CreatedBy:   callerID,
		Title:       req.Body.Title,
		Status:      statusID,
		Description: conv.NullText(req.Body.Description),
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create task")
		return httplib.Response[schemas.TaskResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.TaskResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Task created"},
		Data: schemas.TaskResponse{
			ID:          task.ID,
			Sprint:      task.Sprint,
			Parent:      task.Parent,
			CreatedBy:   task.CreatedBy,
			Title:       task.Title,
			Status:      task.Status,
			Description: task.Description,
			Pr:          task.Pr,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   task.UpdatedAt,
		},
	}
}
