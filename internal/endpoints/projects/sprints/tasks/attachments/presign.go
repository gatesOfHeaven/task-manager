package attachments

import (
	"context"
	"fmt"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/storagelib"
	"time"

	"github.com/google/uuid"
)

type sprintTaskPathParam struct {
	SprintID string `path:"sprintId" validate:"required,uuid"`
	TaskID   string `path:"taskId"   validate:"required,uuid"`
}

type PresignSprintTaskAttachmentEndpoint struct{}

func (PresignSprintTaskAttachmentEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/attachments/presign"
}
func (PresignSprintTaskAttachmentEndpoint) GetMethod() string  { return http.MethodPost }
func (PresignSprintTaskAttachmentEndpoint) GetSummary() string { return "Get presigned upload URL for a sprint task attachment" }

func (PresignSprintTaskAttachmentEndpoint) Handle(
	req httplib.Request[sprintTaskPathParam, pkg.None, schemas.PresignAttachmentBody, pkg.None],
) httplib.Response[schemas.PresignResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	me := httplib.Resolve[dtos.UserDTO](req.Ctx)

	sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.PresignResponse]("Invalid sprint ID")
	}
	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.PresignResponse]("Invalid task ID")
	}

	q := dblib.Queries()

	sprint, err := q.GetSprintByID(req.Ctx, sprintID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.PresignResponse]("Sprint not found")
		}
		return httplib.ErrInternal[schemas.PresignResponse](err)
	}
	if sprint.Project != project.ID {
		return httplib.ErrNotFound[schemas.PresignResponse]("Sprint not found")
	}

	task, err := q.GetTaskByID(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.PresignResponse]("Task not found")
		}
		return httplib.ErrInternal[schemas.PresignResponse](err)
	}
	if task.Sprint != sprintID {
		return httplib.ErrNotFound[schemas.PresignResponse]("Task not found")
	}

	bucket := envlib.MinioConfig.Bucket()
	minioKey := fmt.Sprintf("tasks/%s/%s/%s", req.PathParams.TaskID, uuid.New().String(), req.Body.Filename)

	url, err := storagelib.PresignClient.PresignedPutObject(context.Background(), bucket, minioKey, 15*time.Minute)
	if err != nil {
		return httplib.ErrInternal[schemas.PresignResponse](err)
	}

	attachment, err := q.InsertAttachment(req.Ctx, db.InsertAttachmentParams{
		TaskID:      taskID,
		UploadedBy:  me.GetUUID(),
		Filename:    req.Body.Filename,
		ContentType: req.Body.ContentType,
		MinioKey:    minioKey,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.PresignResponse](err)
	}

	return httplib.Response[schemas.PresignResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Upload URL generated"},
		Data: schemas.PresignResponse{
			FileID:    attachment.ID,
			UploadURL: url.String(),
		},
	}
}
