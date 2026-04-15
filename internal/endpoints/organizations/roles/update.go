package roles

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UpdateRoleEndpoint struct{}

func (UpdateRoleEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/roles/{roleId}" }
func (UpdateRoleEndpoint) GetMethod() string  { return http.MethodPatch }
func (UpdateRoleEndpoint) GetSummary() string { return "Update an organization role" }

func (UpdateRoleEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateOrgRoleBody, pkg.None],
) httplib.Response[schemas.OrgRoleResponse] {
	orgPerms := make([]db.OrgPermission, 0, len(req.Body.OrgPermissions))
	for _, p := range req.Body.OrgPermissions {
		orgPerms = append(orgPerms, db.OrgPermission(p))
	}
	membersPerms := make([]db.OrgMembersPermission, 0, len(req.Body.MembersPermissions))
	for _, p := range req.Body.MembersPermissions {
		membersPerms = append(membersPerms, db.OrgMembersPermission(p))
	}
	rolesPerms := make([]db.OrgRolesPermission, 0, len(req.Body.RolesPermissions))
	for _, p := range req.Body.RolesPermissions {
		rolesPerms = append(rolesPerms, db.OrgRolesPermission(p))
	}

	role, err := dblib.Queries().UpdateOrganizationRole(context.Background(), db.UpdateOrganizationRoleParams{
		ID:                 httplib.Resolve[db.OrganizationRoleContextRow](req.Ctx).OrganizationRole.ID,
		Name:               req.Body.Name,
		OrgPermissions:     orgPerms,
		MembersPermissions: membersPerms,
		RolesPermissions:   rolesPerms,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.OrgRoleResponse]("Role not found")
		}
		return httplib.ErrInternal[schemas.OrgRoleResponse](err)
	}

	return httplib.Response[schemas.OrgRoleResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role updated"},
		Data: schemas.OrgRoleResponse{
			ID:                 role.ID,
			Name:               role.Name,
			OrgPermissions:     role.OrgPermissions,
			MembersPermissions: role.MembersPermissions,
			RolesPermissions:   role.RolesPermissions,
			CreatedAt:          role.CreatedAt,
		},
	}
}
