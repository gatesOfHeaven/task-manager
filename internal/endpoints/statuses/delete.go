package statuses

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"

	"github.com/jackc/pgx/v5"
)

type DeleteStatusEndpoint struct{}

func (DeleteStatusEndpoint) GetPath() string    { return "/api/v1/statuses/{statusId}" }
func (DeleteStatusEndpoint) GetMethod() string  { return "DELETE" }
func (DeleteStatusEndpoint) GetSummary() string { return "Delete a status" }

func (DeleteStatusEndpoint) Handle(
	req httplib.Request[schemas.StatusPathParams, pkg.None, pkg.None, pkg.None],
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

	status, err := q.DeleteStatus(ctx, statusID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Status not found"}}
		}
		loglib.Logger.Error().Err(err).Msg("delete status")
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Status deleted"},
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
