package statuses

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

type CreateUserStatusEndpoint struct{}

func (CreateUserStatusEndpoint) GetPath() string    { return "/api/v1/statuses" }
func (CreateUserStatusEndpoint) GetMethod() string  { return "POST" }
func (CreateUserStatusEndpoint) GetSummary() string { return "Create a personal status" }

func (CreateUserStatusEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateStatusBody, pkg.None],
) httplib.Response[schemas.StatusResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	status, err := req.Db().CreateUserStatus(ctx, db.CreateUserStatusParams{
		CreatedBy:   userID,
		UserID:      userID,
		Name:        req.Body.Name,
		Description: conv.NullText(req.Body.Description),
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create user status")
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.StatusResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Status created"},
		Data: schemas.StatusResponse{
			ID:           status.ID,
			CreatedBy:    status.CreatedBy,
			Organization: status.Organization,
			UserID:       status.UserID,
			Name:         status.Name,
			Description:  status.Description,
			CreatedAt:    status.CreatedAt,
			UpdatedAt:    status.UpdatedAt,
		},
	}
}
