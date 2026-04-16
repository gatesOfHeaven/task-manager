package statuses

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type ListUserStatusesEndpoint struct{}

func (ListUserStatusesEndpoint) GetPath() string    { return "/api/v1/statuses" }
func (ListUserStatusesEndpoint) GetMethod() string  { return "GET" }
func (ListUserStatusesEndpoint) GetSummary() string { return "List my personal statuses" }

func (ListUserStatusesEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.StatusResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[[]schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	rows, err := req.Db().ListStatusesByUser(ctx, userID)
	if err != nil {
		return httplib.Response[[]schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.StatusResponse, len(rows))
	for i, s := range rows {
		result[i] = schemas.StatusResponse{
			ID:           s.ID,
			CreatedBy:    s.CreatedBy,
			Organization: s.Organization,
			UserID:       s.UserID,
			Name:         s.Name,
			Description:  s.Description,
			CreatedAt:    s.CreatedAt,
			UpdatedAt:    s.UpdatedAt,
		}
	}

	return httplib.Response[[]schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Statuses retrieved"},
		Data:       result,
	}
}
