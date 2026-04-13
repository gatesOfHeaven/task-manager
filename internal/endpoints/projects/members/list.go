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

type ListProjectMembersEndpoint struct{}

func (ListProjectMembersEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/members"
}
func (ListProjectMembersEndpoint) GetMethod() string  { return "GET" }
func (ListProjectMembersEndpoint) GetSummary() string { return "List project members" }

func (ListProjectMembersEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.ProjectMemberDetailResponse] {
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[[]schemas.ProjectMemberDetailResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid project ID"}}
	}

	memberList, err := db.New(dblib.DbCtx).ListProjectMembersWithDetails(context.Background(), projectID)
	if err != nil {
		return httplib.Response[[]schemas.ProjectMemberDetailResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.ProjectMemberDetailResponse, len(memberList))
	for i, m := range memberList {
		result[i] = schemas.ProjectMemberDetailResponse{
			ID:      m.ID,
			Project: m.Project,
			User: schemas.ProjectMemberUserInfo{
				ID:    m.UserID,
				Name:  m.UserName,
				Email: m.UserEmail,
			},
			Role: schemas.ProjectMemberRoleInfo{
				ID:              m.RoleID,
				Name:            m.RoleName,
				Permissions:     m.Permissions,
				TaskPermissions: m.TaskPermissions,
			},
			Status:    m.Status,
			CreatedAt: m.CreatedAt,
		}
	}

	return httplib.Response[[]schemas.ProjectMemberDetailResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Members retrieved"},
		Data:       result,
	}
}
