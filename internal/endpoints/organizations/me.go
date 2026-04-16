package organizations

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type GetOrgMeEndpoint struct{}

func (GetOrgMeEndpoint) GetPath() string   { return "/api/v1/organizations/{orgId}/me" }
func (GetOrgMeEndpoint) GetMethod() string { return "GET" }
func (GetOrgMeEndpoint) GetSummary() string {
	return "Get current user's role and permissions in an organization"
}

func (GetOrgMeEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.OrgMemberMeResponse] {
	row, err := dblib.Queries().GetOrganizationMemberWithRole(context.Background(), db.GetOrganizationMemberWithRoleParams{
		Organization: httplib.Resolve[db.Organization](req.Ctx).ID,
		User:         httplib.Resolve[db.User](req.Ctx).ID,
	})
	if err != nil {
		return httplib.Response[schemas.OrgMemberMeResponse]{
			StatusCode: http.StatusNotFound,
			Message:    httplib.ResponseMessage{Code: "not-found", Text: "Member not found"},
		}
	}

	return httplib.Response[schemas.OrgMemberMeResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data: schemas.OrgMemberMeResponse{
			Role:               row.RoleName,
			OrgPermissions:     row.OrgPermissions,
			MembersPermissions: row.MembersPermissions,
			RolesPermissions:   row.RolesPermissions,
		},
	}
}
