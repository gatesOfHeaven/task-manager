package roles

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type DeleteRoleEndpoint struct{}

func (DeleteRoleEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/roles/{roleId}" }
func (DeleteRoleEndpoint) GetMethod() string  { return "DELETE" }
func (DeleteRoleEndpoint) GetSummary() string { return "Delete an organization role" }

func (DeleteRoleEndpoint) Handle(
	req httplib.Request[schemas.OrgRolePathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.OrgRoleResponse] {
	roleID, err := conv.ParseUUID(req.PathParams.RoleID)
	if err != nil {
		return httplib.Response[schemas.OrgRoleResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid role ID"}}
	}

	role, err := req.Db().DeleteOrganizationRole(context.Background(), roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.OrgRoleResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Role not found"}}
		}
		return httplib.Response[schemas.OrgRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.OrgRoleResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role deleted"},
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
