package members

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type ListMembersEndpoint struct{}

func (ListMembersEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/members" }
func (ListMembersEndpoint) GetMethod() string  { return "GET" }
func (ListMembersEndpoint) GetSummary() string { return "List members of an organization" }

func (ListMembersEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.OrgMemberResponse] {
	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[[]schemas.OrgMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}

	rows, err := req.Db().ListOrganizationMembersWithUsers(context.Background(), orgID)
	if err != nil {
		return httplib.Response[[]schemas.OrgMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.OrgMemberResponse, 0, len(rows))
	for _, row := range rows {
		result = append(result, schemas.OrgMemberResponse{
			ID:           row.OrganizationMember.ID,
			Organization: row.OrganizationMember.Organization,
			User:         schemas.OrgUserResponse{ID: row.User.ID, Name: row.User.Name, Email: row.User.Email},
			Role:         row.OrganizationMember.Role,
			Status:       row.OrganizationMember.Status,
			CreatedAt:    row.OrganizationMember.CreatedAt,
		})
	}

	return httplib.Response[[]schemas.OrgMemberResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data:       result,
	}
}
