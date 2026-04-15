package roles

import (
	"database/sql"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListRolesEndpoint struct{}

func (ListRolesEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/roles" }
func (ListRolesEndpoint) GetMethod() string  { return http.MethodGet }
func (ListRolesEndpoint) GetSummary() string { return "List organization roles" }

func (e ListRolesEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.OrgRoleResponse] {
	orgId := httplib.Resolve[db.Organization](req.Ctx).ID
	roles, err := dblib.Queries().ListOrganizationRoles(req.Ctx, orgId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.successResponse([]db.OrganizationRole{})
		}
		return httplib.ErrInternal[[]schemas.OrgRoleResponse](err)
	}
	return e.successResponse(roles)
}

func (ListRolesEndpoint) successResponse(roles []db.OrganizationRole) httplib.Response[[]schemas.OrgRoleResponse] {
	result := make([]schemas.OrgRoleResponse, len(roles))
	for i, r := range roles {
		result[i] = schemas.OrgRoleResponse{
			ID:                 r.ID,
			Name:               r.Name,
			OrgPermissions:     r.OrgPermissions,
			MembersPermissions: r.MembersPermissions,
			RolesPermissions:   r.RolesPermissions,
			CreatedAt:          r.CreatedAt,
		}
	}
	return httplib.Response[[]schemas.OrgRoleResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Roles retrieved"},
		Data:       result,
	}
}
