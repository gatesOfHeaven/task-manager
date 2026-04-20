package attachments

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/storagelib"

	"github.com/minio/minio-go/v7"
)

type personalAttachmentPathParam struct {
	TaskID string `path:"taskId"  validate:"required,uuid"`
	FileID string `path:"fileId"  validate:"required,uuid"`
}

type ConfirmPersonalTaskAttachmentEndpoint struct{}

func (ConfirmPersonalTaskAttachmentEndpoint) GetPath() string {
	return "/api/v1/users/me/tasks/{taskId}/attachments/confirm/{fileId}"
}
func (ConfirmPersonalTaskAttachmentEndpoint) GetMethod() string  { return http.MethodPost }
func (ConfirmPersonalTaskAttachmentEndpoint) GetSummary() string { return "Confirm a personal task attachment upload" }

func (ConfirmPersonalTaskAttachmentEndpoint) Handle(
	req httplib.Request[personalAttachmentPathParam, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.AttachmentResponse] {
	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.AttachmentResponse]("Invalid task ID")
	}
	fileID, err := dblib.ParseUUID(req.PathParams.FileID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.AttachmentResponse]("Invalid file ID")
	}

	q := dblib.Queries()

	pending, err := q.GetPendingAttachment(req.Ctx, db.GetPendingAttachmentParams{
		ID:     fileID,
		TaskID: taskID,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.AttachmentResponse]("Attachment not found or already confirmed")
		}
		return httplib.ErrInternal[schemas.AttachmentResponse](err)
	}

	_, err = storagelib.Client.StatObject(context.Background(), envlib.MinioConfig.Bucket(), pending.MinioKey, minio.StatObjectOptions{})
	if err != nil {
		return httplib.ErrBadRequest[schemas.AttachmentResponse]("File has not been uploaded yet")
	}

	attachment, err := q.ConfirmAttachment(req.Ctx, db.ConfirmAttachmentParams{
		ID:     fileID,
		TaskID: taskID,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.AttachmentResponse](err)
	}

	return httplib.Response[schemas.AttachmentResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Attachment confirmed"},
		Data: schemas.AttachmentResponse{
			ID:          attachment.ID,
			Filename:    attachment.Filename,
			ContentType: attachment.ContentType,
			CreatedAt:   attachment.CreatedAt,
		},
	}
}
