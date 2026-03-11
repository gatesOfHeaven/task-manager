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

type CreateProjectMemberEndpoint struct{}

func (CreateProjectMemberEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/members"
}
func (CreateProjectMemberEndpoint) GetMethod() string  { return "POST" }
func (CreateProjectMemberEndpoint) GetSummary() string { return "Add a member to a project" }

func (CreateProjectMemberEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, schemas.CreateProjectMemberBody, pkg.None],
) httplib.Response[schemas.ProjectMemberResponse] {
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid project ID"}}
	}
	userID, err := conv.ParseUUID(req.Body.UserID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid user ID"}}
	}
	roleID, err := conv.ParseUUID(req.Body.RoleID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid role ID"}}
	}

	member, err := db.New(dblib.DbCtx).CreateProjectMember(context.Background(), db.CreateProjectMemberParams{
		Project: projectID,
		User:    userID,
		Role:    roleID,
		Status:  db.MemberStatusActive,
	})
	if err != nil {
		return httplib.Response[schemas.ProjectMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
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
