package roles

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteRoleEndpoint struct{}

func (DeleteRoleEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/roles/{roleId}" }
func (DeleteRoleEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeleteRoleEndpoint) GetSummary() string { return "Delete an organization role" }

func (DeleteRoleEndpoint) Handle(
	req httplib.Request[schemas.OrgRolePathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	roleID := httplib.Resolve[db.OrganizationRoleContextRow](req.Ctx).OrganizationRole.ID
	if _, err := dblib.Queries().DeleteOrganizationRole(req.Ctx, roleID); err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[pkg.None]("Role not found")
		}
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusNoContent,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role deleted"},
	}
}
