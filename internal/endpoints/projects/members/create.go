package members

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreateProjectMemberEndpoint struct{}

func (CreateProjectMemberEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/members"
}
func (CreateProjectMemberEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateProjectMemberEndpoint) GetSummary() string { return "Add a member to a project" }

func (CreateProjectMemberEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateProjectMemberBody, pkg.None],
) httplib.Response[schemas.ProjectMemberResponse] {
	userID, err := dblib.ParseUUID(req.Body.UserID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.ProjectMemberResponse]("Invalid user ID")
	}
	roleID, err := dblib.ParseUUID(req.Body.RoleID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.ProjectMemberResponse]("Invalid role ID")
	}

	member, err := dblib.Queries().CreateProjectMember(req.Ctx, db.CreateProjectMemberParams{
		Project: httplib.GetFromCtx[db.Project](req.Ctx).ID,
		User:    userID,
		Role:    roleID,
		Status:  db.MemberStatusActive,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectMemberResponse](err)
	}

	return httplib.Response[schemas.ProjectMemberResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Member added"},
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
