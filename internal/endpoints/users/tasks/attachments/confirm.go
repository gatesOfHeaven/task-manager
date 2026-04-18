package attachments

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type personalAttachmentPathParam struct {
	TaskID string `path:"taskId"  validate:"required,uuid"`
	FileID string `path:"fileId"  validate:"required,uuid"`
}

type ConfirmPersonalTaskAttachmentEndpoint struct{}

func (ConfirmPersonalTaskAttachmentEndpoint) GetPath() string {
	return "/api/v1/users/me/tasks/{taskId}/attachments/{fileId}/confirm"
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

	attachment, err := dblib.Queries().ConfirmAttachment(req.Ctx, db.ConfirmAttachmentParams{
		ID:     fileID,
		TaskID: taskID,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.AttachmentResponse]("Attachment not found or already confirmed")
		}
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
