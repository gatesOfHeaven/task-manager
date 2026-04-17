package members

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UpdateMemberEndpoint struct{}

func (UpdateMemberEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/members/{memberId}"
}
func (UpdateMemberEndpoint) GetMethod() string  { return http.MethodPatch }
func (UpdateMemberEndpoint) GetSummary() string { return "Update an organization member" }

func (UpdateMemberEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.UpdateOrgMemberBody, pkg.None],
) httplib.Response[schemas.OrgMemberResponse] {
	q := dblib.Queries()
	memberInfo := httplib.Resolve[db.GetOrganizationMemberInfoByIDRow](req.Ctx)

	roleID, err := dblib.ParseUUID(req.Body.RoleID)
	if err != nil {
		return httplib.ErrInternal[schemas.OrgMemberResponse](err)
	}
	role, err := q.GetOrganizationRoleByID(req.Ctx, roleID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.OrgMemberResponse]("Role not found")
		}
		return httplib.ErrInternal[schemas.OrgMemberResponse](err)
	}

	status := memberInfo.OrganizationMember.Status
	if req.Body.Status != "" {
		status = db.MemberStatus(req.Body.Status)
	}

	member, err := q.UpdateOrganizationMember(req.Ctx, db.UpdateOrganizationMemberParams{
		ID:     memberInfo.OrganizationMember.ID,
		Role:   role.ID,
		Status: status,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.OrgMemberResponse](err)
	}

	return httplib.Response[schemas.OrgMemberResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Member updated"},
		Data: schemas.OrgMemberResponse{
			ID:           member.ID,
			Organization: member.Organization,
			RoleName:     role.Name,
			Status:       member.Status,
			CreatedAt:    member.CreatedAt,
			User: schemas.OrgUserResponse{
				ID:    memberInfo.User.ID,
				Name:  memberInfo.User.Name,
				Email: memberInfo.User.Email,
			},
		},
	}
}
