package events

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreateSprintTaskEventEndpoint struct{}

func (CreateSprintTaskEventEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/events"
}
func (CreateSprintTaskEventEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateSprintTaskEventEndpoint) GetSummary() string { return "Create a comment on a sprint task" }

func (CreateSprintTaskEventEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateTaskCommentBody, pkg.None],
) httplib.Response[pkg.None] {
	task := httplib.Resolve[db.Task](req.Ctx)
	me := httplib.Resolve[db.User](req.Ctx)

	err := dblib.Queries().CreateCommentTaskEvent(req.Ctx, db.CreateCommentTaskEventParams{
		Task:    task.ID,
		User:    me.ID,
		Content: dblib.NullText(req.Body.Content),
	})
	if err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Comment created"},
	}
}
