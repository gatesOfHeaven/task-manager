package statuses

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type OrgUpdateStatusEndpoint struct{}

func (OrgUpdateStatusEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/statuses/{statusId}"
}
func (OrgUpdateStatusEndpoint) GetMethod() string  { return http.MethodPatch }
func (OrgUpdateStatusEndpoint) GetSummary() string { return "Update an org status" }

func (OrgUpdateStatusEndpoint) Handle(
	req httplib.Request[schemas.OrgStatusPathParams, pkg.None, schemas.UpdateStatusBody, pkg.None],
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
		return httplib.ErrForbidden[schemas.StatusResponse]("Cannot modify system status")
	}
	if existing.Organization != org.ID {
		return httplib.ErrNotFound[schemas.StatusResponse]("Status not found")
	}

	name := existing.Name
	if req.Body.Name != "" {
		name = req.Body.Name
	}
	description := existing.Description
	if req.Body.Description != "" {
		description = dblib.NullText(req.Body.Description)
	}

	updated, err := q.UpdateStatus(req.Ctx, db.UpdateStatusParams{
		ID:          statusID,
		Name:        name,
		Description: description,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	return httplib.Response[schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Status updated"},
		Data:       statusResponse(updated),
	}
}
