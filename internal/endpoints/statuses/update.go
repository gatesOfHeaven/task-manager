package statuses

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"

	"github.com/jackc/pgx/v5"
)

type UpdateStatusEndpoint struct{}

func (UpdateStatusEndpoint) GetPath() string    { return "/api/v1/statuses/{statusId}" }
func (UpdateStatusEndpoint) GetMethod() string  { return "PUT" }
func (UpdateStatusEndpoint) GetSummary() string { return "Update a status" }

func (UpdateStatusEndpoint) Handle(
	req httplib.Request[schemas.StatusPathParams, pkg.None, schemas.UpdateStatusBody, pkg.None],
) httplib.Response[schemas.StatusResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	statusID, err := conv.ParseUUID(req.PathParams.StatusID)
	if err != nil {
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Status not found"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()
	existing, err := q.GetStatusByID(ctx, statusID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Status not found"}}
		}
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	if !isStatusOwner(ctx, q, existing, callerID) {
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Access denied"}}
	}

	params := db.UpdateStatusParams{
		ID:          statusID,
		Name:        existing.Name,
		Description: existing.Description,
	}
	if req.Body.Name != "" {
		params.Name = req.Body.Name
	}
	if req.Body.Description != "" {
		params.Description = conv.NullText(req.Body.Description)
	}

	status, err := q.UpdateStatus(ctx, params)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("update status")
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Status updated"},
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
