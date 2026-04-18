package statuses

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type OrgListStatusesEndpoint struct{}

func (OrgListStatusesEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/statuses" }
func (OrgListStatusesEndpoint) GetMethod() string  { return http.MethodGet }
func (OrgListStatusesEndpoint) GetSummary() string { return "List org statuses (system + org)" }

func (OrgListStatusesEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.StatusResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)

	dbStatuses, err := dblib.Queries().ListOrgStatuses(req.Ctx, org.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.StatusResponse](err)
	}

	response := make([]schemas.StatusResponse, len(dbStatuses))
	for i, s := range dbStatuses {
		response[i] = statusResponse(s)
	}

	return httplib.Response[[]schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Statuses retrieved"},
		Data:       response,
	}
}
