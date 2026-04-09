package roles

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type UpdateRoleEndpoint struct{}

func (UpdateRoleEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/roles/{roleId}" }
func (UpdateRoleEndpoint) GetMethod() string  { return "PATCH" }
func (UpdateRoleEndpoint) GetSummary() string { return "Update an organization role" }

func (UpdateRoleEndpoint) Handle(
	req httplib.Request[schemas.OrgRolePathParams, pkg.None, schemas.CreateOrgRoleBody, pkg.None],
) httplib.Response[schemas.OrgRoleResponse] {
	roleID, err := conv.ParseUUID(req.PathParams.RoleID)
	if err != nil {
		return httplib.Response[schemas.OrgRoleResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid role ID"}}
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

	role, err := req.Db().UpdateOrganizationRole(context.Background(), db.UpdateOrganizationRoleParams{
		ID:                 roleID,
		Name:               req.Body.Name,
		OrgPermissions:     orgPerms,
		MembersPermissions: membersPerms,
		RolesPermissions:   rolesPerms,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.OrgRoleResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Role not found"}}
		}
		return httplib.Response[schemas.OrgRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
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
