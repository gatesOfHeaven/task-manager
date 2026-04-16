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

type CreateOrgStatusEndpoint struct{}

func (CreateOrgStatusEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/statuses" }
func (CreateOrgStatusEndpoint) GetMethod() string  { return "POST" }
func (CreateOrgStatusEndpoint) GetSummary() string { return "Create an org-scoped status" }

func (CreateOrgStatusEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, schemas.CreateStatusBody, pkg.None],
) httplib.Response[schemas.StatusResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}
	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	status, err := req.Db().CreateStatus(ctx, db.CreateStatusParams{
		CreatedBy:    userID,
		Organization: orgID,
		Name:         req.Body.Name,
		Description:  conv.NullText(req.Body.Description),
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create org status")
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
