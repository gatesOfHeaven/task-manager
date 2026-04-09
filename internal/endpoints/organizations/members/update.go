package members

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type UpdateMemberEndpoint struct{}

func (UpdateMemberEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/members/{memberId}" }
func (UpdateMemberEndpoint) GetMethod() string  { return "PATCH" }
func (UpdateMemberEndpoint) GetSummary() string { return "Update an organization member" }

func (UpdateMemberEndpoint) Handle(
	req httplib.Request[schemas.OrgMemberPathParams, pkg.None, schemas.UpdateOrgMemberBody, pkg.None],
) httplib.Response[schemas.OrgMemberResponse] {
	ctx := context.Background()
	q := req.Db()

	memberID, err := conv.ParseUUID(req.PathParams.MemberID)
	if err != nil {
		return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Member not found"}}
	}

	member, err := q.GetOrganizationMemberByID(ctx, memberID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Member not found"}}
		}
		return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	if req.Body.RoleID != "" {
		roleID, err := conv.ParseUUID(req.Body.RoleID)
		if err == nil {
			member, err = q.UpdateOrganizationMemberRole(ctx, db.UpdateOrganizationMemberRoleParams{ID: memberID, Role: roleID})
			if err != nil {
				return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
			}
		}
	}

	if req.Body.Status != "" {
		member, err = q.UpdateOrganizationMemberStatus(ctx, db.UpdateOrganizationMemberStatusParams{
			ID:     memberID,
			Status: db.MemberStatus(req.Body.Status),
		})
		if err != nil {
			return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
	}

	user, _ := q.GetUserByID(ctx, member.User)
	role, _ := q.GetOrganizationRoleByID(ctx, member.Role)

	return httplib.Response[schemas.OrgMemberResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Member updated"},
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
