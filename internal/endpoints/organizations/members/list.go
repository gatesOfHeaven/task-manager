package members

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

type ListMembersEndpoint struct{}

func (ListMembersEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/members" }
func (ListMembersEndpoint) GetMethod() string  { return http.MethodGet }
func (ListMembersEndpoint) GetSummary() string { return "List members of an organization" }

func (e ListMembersEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.OrgMemberResponse] {
	orgID := httplib.Resolve[db.Organization](req.Ctx).ID
	rows, err := dblib.Queries().ListOrganizationMembersWithUsersAndRoles(req.Ctx, orgID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.successResponse([]db.ListOrganizationMembersWithUsersAndRolesRow{})
		}
		return httplib.ErrInternal[[]schemas.OrgMemberResponse](err)
	}
	return e.successResponse(rows)
}

func (ListMembersEndpoint) successResponse(rows []db.ListOrganizationMembersWithUsersAndRolesRow) httplib.Response[[]schemas.OrgMemberResponse] {
	result := make([]schemas.OrgMemberResponse, 0, len(rows))
	for _, row := range rows {
		result = append(result, schemas.OrgMemberResponse{
			ID:           row.OrganizationMember.ID,
			Organization: row.OrganizationMember.Organization,
			User:         schemas.OrgUserResponse{ID: row.User.ID, Name: row.User.Name, Email: row.User.Email},
			RoleName:     row.RoleName,
			Status:       row.OrganizationMember.Status,
			CreatedAt:    row.OrganizationMember.CreatedAt,
		})
	}
	return httplib.Response[[]schemas.OrgMemberResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Members retrieved"},
		Data:       result,
	}
}
