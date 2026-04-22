package tasks

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreateSprintTaskCommentEndpoint struct{}

func (CreateSprintTaskCommentEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/comment"
}
func (CreateSprintTaskCommentEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateSprintTaskCommentEndpoint) GetSummary() string { return "Create a comment on a sprint task" }

func (CreateSprintTaskCommentEndpoint) Handle(
	req httplib.Request[sprintTaskPathParam, pkg.None, schemas.CreateTaskCommentBody, pkg.None],
) httplib.Response[pkg.None] {
	project := httplib.Resolve[db.Project](req.Ctx)
	me := httplib.Resolve[db.User](req.Ctx)

	sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.ErrUnprocessable[pkg.None]("Invalid sprint ID")
	}
	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[pkg.None]("Invalid task ID")
	}

	q := dblib.Queries()

	sprint, err := q.GetSprintByID(req.Ctx, sprintID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[pkg.None]("Sprint not found")
		}
		return httplib.ErrInternal[pkg.None](err)
	}
	if sprint.Project != project.ID {
		return httplib.ErrNotFound[pkg.None]("Sprint not found")
	}

	task, err := q.GetTaskByID(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[pkg.None]("Task not found")
		}
		return httplib.ErrInternal[pkg.None](err)
	}
	if task.Sprint != sprintID {
		return httplib.ErrNotFound[pkg.None]("Task not found")
	}

	err = q.CreateCommentTaskEvent(req.Ctx, db.CreateCommentTaskEventParams{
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
