package attachments

import (
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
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
		response[i] = schemas.AttachmentResponse{
			ID:          a.ID,
			Filename:    a.Filename,
			ContentType: a.ContentType,
			CreatedAt:   a.CreatedAt,
		}
	}

	return httplib.Response[[]schemas.AttachmentResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Attachments retrieved"},
		Data:       response,
	}
}
