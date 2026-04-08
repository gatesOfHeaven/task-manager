package members

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type CreateMemberEndpoint struct{}

func (CreateMemberEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/members" }
func (CreateMemberEndpoint) GetMethod() string  { return "POST" }
func (CreateMemberEndpoint) GetSummary() string { return "Add a member to an organization" }

func (CreateMemberEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, schemas.CreateOrgMemberBody, pkg.None],
) httplib.Response[schemas.OrgMemberResponse] {
	ctx := context.Background()
	q := req.Db()

	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}
	userID, err := conv.ParseUUID(req.Body.UserID)
	if err != nil {
		return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid user_id"}}
	}
	roleID, err := conv.ParseUUID(req.Body.RoleID)
	if err != nil {
		return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid role_id"}}
	}

	member, err := q.CreateOrganizationMember(ctx, db.CreateOrganizationMemberParams{
		Organization: orgID,
		User:         userID,
		Role:         roleID,
		Status:       db.MemberStatusActive,
	})
	if err != nil {
		return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	user, err := q.GetUserByID(ctx, userID)
	if err != nil {
		return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	role, err := q.GetOrganizationRoleByID(ctx, roleID)
	if err != nil {
		return httplib.Response[schemas.OrgMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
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
