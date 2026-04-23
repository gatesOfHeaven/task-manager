package attachments

import (
	"context"
	"fmt"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/storagelib"
	"time"

	"github.com/google/uuid"
)

type personalTaskPathParam struct {
	TaskID string `path:"taskId" validate:"required,uuid"`
}

type PresignPersonalTaskAttachmentEndpoint struct{}

func (PresignPersonalTaskAttachmentEndpoint) GetPath() string {
	return "/api/v1/users/me/tasks/{taskId}/attachments/presign"
}
func (PresignPersonalTaskAttachmentEndpoint) GetMethod() string  { return http.MethodPost }
func (PresignPersonalTaskAttachmentEndpoint) GetSummary() string { return "Get presigned upload URL for a personal task attachment" }

func (PresignPersonalTaskAttachmentEndpoint) Handle(
	req httplib.Request[personalTaskPathParam, pkg.None, schemas.PresignAttachmentBody, pkg.None],
) httplib.Response[schemas.PresignResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.PresignResponse]("Invalid task ID")
	}

	q := dblib.Queries()

	task, err := q.GetTaskByID(req.Ctx, taskID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.PresignResponse]("Task not found")
		}
		return httplib.ErrInternal[schemas.PresignResponse](err)
	}
	if task.CreatedBy != me.ID {
		return httplib.ErrForbidden[schemas.PresignResponse]("You do not own this task")
	}

	bucket := envlib.MinioConfig.Bucket()
	minioKey := fmt.Sprintf("tasks/%s/pending/%s/%s", req.PathParams.TaskID, uuid.New().String(), req.Body.Filename)

	url, err := storagelib.PresignClient.PresignedPutObject(context.Background(), bucket, minioKey, 15*time.Minute)
	if err != nil {
		return httplib.ErrInternal[schemas.PresignResponse](err)
	}

	attachment, err := q.InsertAttachment(req.Ctx, db.InsertAttachmentParams{
		TaskID:      taskID,
		UploadedBy:  me.ID,
		Filename:    req.Body.Filename,
		ContentType: req.Body.ContentType,
		MinioKey:    minioKey,
		FileSize:    req.Body.FileSize,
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
