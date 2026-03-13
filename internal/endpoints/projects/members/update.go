package members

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

type UpdateProjectMemberEndpoint struct{}

func (UpdateProjectMemberEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/members/{memberId}"
}
func (UpdateProjectMemberEndpoint) GetMethod() string  { return "PATCH" }
func (UpdateProjectMemberEndpoint) GetSummary() string { return "Update a project member" }

func (UpdateProjectMemberEndpoint) Handle(
	req httplib.Request[schemas.ProjectMemberPathParams, pkg.None, schemas.UpdateProjectMemberBody, pkg.None],
) httplib.Response[schemas.ProjectMemberResponse] {
	memberID, err := conv.ParseUUID(req.PathParams.MemberID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid member ID"}}
	}

	q := db.New(dblib.DbCtx)
	ctx := context.Background()

	member, err := q.GetProjectMemberByID(ctx, memberID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Member not found"}}
	}

	if req.Body.RoleID != "" {
		roleID, err := conv.ParseUUID(req.Body.RoleID)
		if err != nil {
			return httplib.Response[schemas.ProjectMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid role ID"}}
		}
		member, err = q.UpdateProjectMemberRole(ctx, db.UpdateProjectMemberRoleParams{ID: memberID, Role: roleID})
		if err != nil {
			return httplib.Response[schemas.ProjectMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
	}

	if req.Body.Status != "" {
		member, err = q.UpdateProjectMemberStatus(ctx, db.UpdateProjectMemberStatusParams{ID: memberID, Status: db.MemberStatus(req.Body.Status)})
		if err != nil {
			return httplib.Response[schemas.ProjectMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
	}

	return httplib.Response[schemas.ProjectMemberResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Member updated"},
		Data: schemas.ProjectMemberResponse{
			ID:        member.ID,
			Project:   member.Project,
			User:      member.User,
			Role:      member.Role,
			Status:    member.Status,
			CreatedAt: member.CreatedAt,
		},
	}
}
