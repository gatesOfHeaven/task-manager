package organizations

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type GetOrgMeEndpoint struct{}

func (GetOrgMeEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/me" }
func (GetOrgMeEndpoint) GetMethod() string  { return "GET" }
func (GetOrgMeEndpoint) GetSummary() string { return "Get current user's role and permissions in an organization" }

func (GetOrgMeEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.OrgMemberMeResponse] {
	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.OrgMemberMeResponse]{
			StatusCode: http.StatusBadRequest,
			Message:    httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"},
		}
	}

	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)
	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.OrgMemberMeResponse]{
			StatusCode: http.StatusInternalServerError,
			Message:    httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"},
		}
	}

	row, err := req.Db().GetOrganizationMemberWithRole(context.Background(), db.GetOrganizationMemberWithRoleParams{
		Organization: orgID,
		User:         userID,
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
