package statuses

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UserDeleteStatusEndpoint struct{}

func (UserDeleteStatusEndpoint) GetPath() string    { return "/api/v1/users/me/statuses/{statusId}" }
func (UserDeleteStatusEndpoint) GetMethod() string  { return http.MethodDelete }
func (UserDeleteStatusEndpoint) GetSummary() string { return "Delete a personal status" }

func (UserDeleteStatusEndpoint) Handle(
	req httplib.Request[schemas.UserStatusPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.StatusResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	statusID, err := dblib.ParseUUID(req.PathParams.StatusID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.StatusResponse]("Invalid status ID")
	}

	q := dblib.Queries()

	existing, err := q.GetStatusByID(req.Ctx, statusID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.StatusResponse]("Status not found")
		}
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	if existing.IsDefault {
		// For system statuses, remove the preference row (hides it for this user).
		pref, err := q.DeleteUserStatusPreference(req.Ctx, db.DeleteUserStatusPreferenceParams{
			StatusID: statusID,
			UserID:   me.ID,
		})
		if err != nil {
			if dblib.NoRowsErr(err) {
				return httplib.ErrNotFound[schemas.StatusResponse]("Status not found")
			}
			return httplib.ErrInternal[schemas.StatusResponse](err)
		}
		_ = pref
		return httplib.Response[schemas.StatusResponse]{
			StatusCode: http.StatusOK,
			Message:    httplib.ResponseMessage{Code: "success", Text: "Status hidden"},
			Data:       statusResponse(existing),
		}
	}

	if existing.CreatedBy != me.ID {
		return httplib.ErrNotFound[schemas.StatusResponse]("Status not found")
	}

	deleted, err := q.DeleteStatus(req.Ctx, statusID)
	if err != nil {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	if _, err = q.DeleteUserStatusPreference(req.Ctx, db.DeleteUserStatusPreferenceParams{
		StatusID: statusID,
		UserID:   me.ID,
	}); err != nil && !dblib.NoRowsErr(err) {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	return httplib.Response[schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Status deleted"},
		Data:       statusResponse(deleted),
	}
}
