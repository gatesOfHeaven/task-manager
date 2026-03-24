package members

import (
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type UpdateMemberEndpoint struct{}

func (UpdateMemberEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/members/{memberId}"
}
func (UpdateMemberEndpoint) GetMethod() string  { return "PATCH" }
func (UpdateMemberEndpoint) GetSummary() string { return "Update an organization member" }

func (UpdateMemberEndpoint) Handle(
	req httplib.Request[schemas.OrgMemberPathParams, pkg.None, schemas.UpdateOrgMemberBody, pkg.None],
) httplib.Response[schemas.OrgMemberResponse] {
	q := dblib.Queries()

	memberID, err := dblib.ParseUUID(req.PathParams.MemberID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.OrgMemberResponse]("Invalid member ID")
	}

	member, err := q.GetOrganizationMemberByID(req.Ctx, memberID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.ErrNotFound[schemas.OrgMemberResponse]("Member not found")
		}
		return httplib.ErrInternal[schemas.OrgMemberResponse](err)
	}

	user, err := q.GetUserByID(req.Ctx, member.User)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.ErrNotFound[schemas.OrgMemberResponse]("Member not found")
		}
		return httplib.ErrInternal[schemas.OrgMemberResponse](err)
	}

	if req.Body.RoleID != "" {
		roleID, err := dblib.ParseUUID(req.Body.RoleID)
		if err == nil {
			member, err = q.UpdateOrganizationMemberRole(req.Ctx, db.UpdateOrganizationMemberRoleParams{ID: memberID, Role: roleID})
			if err != nil {
				return httplib.ErrInternal[schemas.OrgMemberResponse](err)
			}
		}
	}

	if req.Body.Status != "" {
		member, err = q.UpdateOrganizationMemberStatus(req.Ctx, db.UpdateOrganizationMemberStatusParams{
			ID:     memberID,
			Status: db.MemberStatus(req.Body.Status),
		})
		if err != nil {
			return httplib.ErrInternal[schemas.OrgMemberResponse](err)
		}
	}

	return httplib.Response[schemas.OrgMemberResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Member updated"},
		Data: schemas.OrgMemberResponse{
			ID:           member.ID,
			Organization: member.Organization,
			User:         schemas.OrgUserResponse{ID: user.ID, Name: user.Name, Email: user.Email},
			Role:         member.Role,
			Status:       member.Status,
			CreatedAt:    member.CreatedAt,
		},
	}
}
