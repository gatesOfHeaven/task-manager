package organizations

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteOrgEndpoint struct{}

func (DeleteOrgEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}" }
func (DeleteOrgEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeleteOrgEndpoint) GetSummary() string { return "Soft-delete an organization" }

func (DeleteOrgEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	orgID := httplib.GetFromCtx[db.Organization](req.Ctx).ID
	if _, err := dblib.Queries().DeleteOrganization(req.Ctx, orgID); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
