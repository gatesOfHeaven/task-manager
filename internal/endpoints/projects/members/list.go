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
) httplib.Response[[]schemas.ProjectMemberResponse] {
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[[]schemas.ProjectMemberResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid project ID"}}
	}

	memberList, err := db.New(dblib.DbCtx).ListProjectMembers(context.Background(), projectID)
	if err != nil {
		return httplib.Response[[]schemas.ProjectMemberResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.ProjectMemberResponse, len(memberList))
	for i, m := range memberList {
		result[i] = schemas.ProjectMemberResponse{
			ID:        m.ID,
			Project:   m.Project,
			User:      m.User,
			Role:      m.Role,
			Status:    m.Status,
			CreatedAt: m.CreatedAt,
		}
	}

	return httplib.Response[[]schemas.ProjectMemberResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Members retrieved"},
		Data:       result,
	}
}
