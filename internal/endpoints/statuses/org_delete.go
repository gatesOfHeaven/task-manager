package statuses

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type OrgDeleteStatusEndpoint struct{}

func (OrgDeleteStatusEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/statuses/{statusId}"
}
func (OrgDeleteStatusEndpoint) GetMethod() string  { return http.MethodDelete }
func (OrgDeleteStatusEndpoint) GetSummary() string { return "Delete an org status" }

func (OrgDeleteStatusEndpoint) Handle(
	req httplib.Request[schemas.OrgStatusPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.StatusResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)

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
		// For system statuses, remove the preference row (hides it for this org).
		pref, err := q.DeleteOrgStatusPreference(req.Ctx, db.DeleteOrgStatusPreferenceParams{
			StatusID: statusID,
			OrgID:    org.ID,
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

	if existing.Organization != org.ID {
		return httplib.ErrNotFound[schemas.StatusResponse]("Status not found")
	}

	deleted, err := q.DeleteStatus(req.Ctx, statusID)
	if err != nil {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	if _, err = q.DeleteOrgStatusPreference(req.Ctx, db.DeleteOrgStatusPreferenceParams{
		StatusID: statusID,
		OrgID:    org.ID,
	}); err != nil && !dblib.NoRowsErr(err) {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	return httplib.Response[schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Status deleted"},
		Data:       statusResponse(deleted),
	}
}
