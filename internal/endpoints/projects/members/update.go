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

type UpdateProjectMemberEndpoint struct{}

func (UpdateProjectMemberEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/members/{memberId}"
}
func (UpdateProjectMemberEndpoint) GetMethod() string  { return http.MethodPatch }
func (UpdateProjectMemberEndpoint) GetSummary() string { return "Update a project member" }

func (UpdateProjectMemberEndpoint) Handle(
	req httplib.Request[schemas.ProjectMemberPathParams, pkg.None, schemas.UpdateProjectMemberBody, pkg.None],
) httplib.Response[schemas.ProjectMemberResponse] {
	memberID, err := dblib.ParseUUID(req.PathParams.MemberID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.ProjectMemberResponse]("Invalid member ID")
	}

	q := dblib.Queries()

	member, err := q.GetProjectMemberByID(req.Ctx, memberID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return httplib.ErrNotFound[schemas.ProjectMemberResponse]("Member not found")
		}
		return httplib.ErrInternal[schemas.ProjectMemberResponse](err)
	}

	if req.Body.RoleID != "" {
		roleID, err := dblib.ParseUUID(req.Body.RoleID)
		if err != nil {
			return httplib.ErrUnprocessable[schemas.ProjectMemberResponse]("Invalid role ID")
		}
		member, err = q.UpdateProjectMemberRole(req.Ctx, db.UpdateProjectMemberRoleParams{ID: memberID, Role: roleID})
		if err != nil {
			return httplib.ErrInternal[schemas.ProjectMemberResponse](err)
		}
	}

	if req.Body.Status != "" {
		member, err = q.UpdateProjectMemberStatus(req.Ctx, db.UpdateProjectMemberStatusParams{
			ID:     memberID,
			Status: db.MemberStatus(req.Body.Status),
		})
		if err != nil {
			return httplib.ErrInternal[schemas.ProjectMemberResponse](err)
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
