package roles

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListRolesEndpoint struct{}

func (ListRolesEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/roles" }
func (ListRolesEndpoint) GetMethod() string  { return "GET" }
func (ListRolesEndpoint) GetSummary() string { return "List organization roles" }

func (ListRolesEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.OrgRoleResponse] {
	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[[]schemas.OrgRoleResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}

	roleList, err := db.New(dblib.DbCtx).ListOrganizationRoles(context.Background(), orgID)
	if err != nil {
		return httplib.Response[[]schemas.OrgRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.OrgRoleResponse, len(roleList))
	for i, r := range roleList {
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
