package members

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreateMemberEndpoint struct{}

func (CreateMemberEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/members" }
func (CreateMemberEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateMemberEndpoint) GetSummary() string { return "Add a member to an organization" }

func (CreateMemberEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateOrgMemberBody, pkg.None],
) httplib.Response[schemas.OrgMemberResponse] {
	q := dblib.Queries()

	userID, err := dblib.ParseUUID(req.Body.UserID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.OrgMemberResponse]("Invalid member ID")
	}
	user, err := q.GetUserByID(req.Ctx, userID)
	if err != nil {
		return httplib.ErrNotFound[schemas.OrgMemberResponse]("User not found")
	}

	roleID, err := dblib.ParseUUID(req.Body.RoleID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.OrgMemberResponse]("Invalid role ID")
	}
	if _, err := q.GetOrganizationRoleByID(req.Ctx, roleID); err != nil {
		return httplib.ErrNotFound[schemas.OrgMemberResponse]("Role not found")
	}

	member, err := q.CreateOrganizationMember(req.Ctx, db.CreateOrganizationMemberParams{
		Organization: httplib.Resolve[db.Organization](req.Ctx).ID,
		User:         userID,
		Role:         roleID,
		Status:       db.MemberStatusActive,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.OrgMemberResponse](err)
	}

	role, err := q.GetOrganizationRoleByID(req.Ctx, roleID)
	if err != nil {
		return httplib.ErrInternal[schemas.OrgMemberResponse](err)
	}

	return httplib.Response[schemas.OrgMemberResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Member added"},
		Data: schemas.OrgMemberResponse{
			ID:           member.ID,
			Organization: member.Organization,
			User:         schemas.OrgUserResponse{ID: user.ID, Name: user.Name, Email: user.Email},
			RoleName:     role.Name,
			Status:       member.Status,
			CreatedAt:    member.CreatedAt,
		},
	}
}
