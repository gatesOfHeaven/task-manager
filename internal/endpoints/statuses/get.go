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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type GetStatusEndpoint struct{}

func (GetStatusEndpoint) GetPath() string    { return "/api/v1/statuses/{statusId}" }
func (GetStatusEndpoint) GetMethod() string  { return "GET" }
func (GetStatusEndpoint) GetSummary() string { return "Get a status by ID" }

func (GetStatusEndpoint) Handle(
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
	status, err := q.GetStatusByID(ctx, statusID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Status not found"}}
		}
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	if !isStatusOwner(ctx, q, status, callerID) {
		return httplib.Response[schemas.StatusResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Access denied"}}
	}

	return httplib.Response[schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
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

// isStatusOwner returns true if callerID owns the status (user-scoped match or org member).
func isStatusOwner(ctx context.Context, q *db.Queries, status db.Status, callerID pgtype.UUID) bool {
	if status.UserID.Valid {
		return status.UserID == callerID
	}
	if status.Organization.Valid {
		_, err := q.GetOrganizationMember(ctx, db.GetOrganizationMemberParams{
			Organization: status.Organization,
			User:         callerID,
		})
		return err == nil
	}
	return false
}
