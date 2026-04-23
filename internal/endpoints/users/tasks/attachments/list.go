package attachments

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/storagelib"
	"time"
)

type ListPersonalTaskAttachmentsEndpoint struct{}

func (ListPersonalTaskAttachmentsEndpoint) GetPath() string {
	return "/api/v1/users/me/tasks/{taskId}/attachments"
}
func (ListPersonalTaskAttachmentsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListPersonalTaskAttachmentsEndpoint) GetSummary() string { return "List attachments for a personal task" }

func (ListPersonalTaskAttachmentsEndpoint) Handle(
	req httplib.Request[personalTaskPathParam, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.AttachmentResponse] {
	taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
	if err != nil {
		return httplib.ErrUnprocessable[[]schemas.AttachmentResponse]("Invalid task ID")
	}

	items, err := dblib.Queries().ListConfirmedAttachments(req.Ctx, taskID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.AttachmentResponse](err)
	}

	response := make([]schemas.AttachmentResponse, len(items))
	for i, a := range items {
		presignedURL, err := storagelib.PresignClient.PresignedGetObject(context.Background(), envlib.MinioConfig.Bucket(), a.MinioKey, time.Hour, nil)
		if err != nil {
			return httplib.ErrInternal[[]schemas.AttachmentResponse](err)
		}
		response[i] = schemas.AttachmentResponse{
			ID:          a.ID,
			Filename:    a.Filename,
			ContentType: a.ContentType,
			FileSize:    a.FileSize,
			CreatedAt:   a.CreatedAt,
			URL:         presignedURL.String(),
		}
	}

	return httplib.Response[[]schemas.AttachmentResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Attachments retrieved"},
		Data:       response,
	}
}
