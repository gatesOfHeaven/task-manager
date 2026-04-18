package statuses

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type OrgCreateStatusEndpoint struct{}

func (OrgCreateStatusEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/statuses" }
func (OrgCreateStatusEndpoint) GetMethod() string  { return http.MethodPost }
func (OrgCreateStatusEndpoint) GetSummary() string { return "Create an org status" }

func (OrgCreateStatusEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateStatusBody, pkg.None],
) httplib.Response[schemas.StatusResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)

	q := dblib.Queries()

	status, err := q.CreateOrgStatus(req.Ctx, db.CreateOrgStatusParams{
		Organization: org.ID,
		Name:         req.Body.Name,
		Description:  dblib.NullText(req.Body.Description),
	})
	if err != nil {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	maxPos, err := q.GetMaxOrgPreferencePosition(req.Ctx, org.ID)
	if err != nil {
		return httplib.ErrInternal[schemas.StatusResponse](err)
	}

	if _, err = q.InsertStatusPreference(req.Ctx, db.InsertStatusPreferenceParams{
		StatusID: status.ID,
		OrgID:    org.ID,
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
