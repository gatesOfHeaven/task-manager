package roles

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type CreateRoleEndpoint struct{}

func (CreateRoleEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/roles" }
func (CreateRoleEndpoint) GetMethod() string  { return "POST" }
func (CreateRoleEndpoint) GetSummary() string { return "Create an organization role" }

func (CreateRoleEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, schemas.CreateOrgRoleBody, pkg.None],
) httplib.Response[schemas.OrgRoleResponse] {
	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.OrgRoleResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}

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

	role, err := req.Db().CreateOrganizationRole(context.Background(), db.CreateOrganizationRoleParams{
		Organization:       orgID,
		Name:               req.Body.Name,
		OrgPermissions:     orgPerms,
		MembersPermissions: membersPerms,
		RolesPermissions:   rolesPerms,
	})
	if err != nil {
		return httplib.Response[schemas.OrgRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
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
