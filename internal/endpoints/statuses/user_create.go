package statuses

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UserCreateStatusEndpoint struct{}

func (UserCreateStatusEndpoint) GetPath() string    { return "/api/v1/users/me/statuses" }
func (UserCreateStatusEndpoint) GetMethod() string  { return http.MethodPost }
func (UserCreateStatusEndpoint) GetSummary() string { return "Create a personal status" }

func (UserCreateStatusEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateStatusBody, pkg.None],
) httplib.Response[schemas.StatusResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	q := dblib.Queries()

	status, err := q.CreateUserStatus(req.Ctx, db.CreateUserStatusParams{
		CreatedBy:   me.ID,
		Name:        req.Body.Name,
		Description: dblib.NullText(req.Body.Description),
	})
	if err != nil {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	// Seed system status preferences the user doesn't have yet (idempotent).
	if err = q.SeedUserSystemPreferences(req.Ctx, me.ID); err != nil {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	maxPos, err := q.GetMaxUserPreferencePosition(req.Ctx, me.ID)
	if err != nil {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	if _, err = q.InsertStatusPreference(req.Ctx, db.InsertStatusPreferenceParams{
		StatusID: status.ID,
		UserID:   me.ID,
		Position: maxPos + 1,
	}); err != nil {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	return httplib.Response[schemas.StatusResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Status created"},
		Data:       statusResponse(status),
	}
}
