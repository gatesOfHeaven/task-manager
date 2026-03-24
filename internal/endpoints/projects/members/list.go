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

type ListProjectMembersEndpoint struct{}

func (ListProjectMembersEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/members"
}
func (ListProjectMembersEndpoint) GetMethod() string  { return http.MethodGet }
func (ListProjectMembersEndpoint) GetSummary() string { return "List project members" }

func (e ListProjectMembersEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.ProjectMemberResponse] {
	members, err := dblib.Queries().ListProjectMembers(req.Ctx, httplib.GetFromCtx[db.Project](req.Ctx).ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.successResponse(members)
		}
		return httplib.ErrInternal[[]schemas.ProjectMemberResponse](err)
	}
	return e.successResponse(members)
}

func (ListProjectMembersEndpoint) successResponse(members []db.ProjectMember) httplib.Response[[]schemas.ProjectMemberResponse] {
	result := make([]schemas.ProjectMemberResponse, len(members))
	for i, m := range members {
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
