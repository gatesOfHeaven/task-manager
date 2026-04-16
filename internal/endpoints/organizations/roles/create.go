package roles

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreateRoleEndpoint struct{}

func (CreateRoleEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/roles" }
func (CreateRoleEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateRoleEndpoint) GetSummary() string { return "Create an organization role" }

func (CreateRoleEndpoint) Handle(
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

	role, err := dblib.Queries().CreateOrganizationRole(req.Ctx, db.CreateOrganizationRoleParams{
		Organization:       httplib.Resolve[db.Organization](req.Ctx).ID,
		Name:               req.Body.Name,
		OrgPermissions:     orgPerms,
		MembersPermissions: membersPerms,
		RolesPermissions:   rolesPerms,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.OrgRoleResponse](err)
	}

	return httplib.Response[schemas.OrgRoleResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role created"},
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
