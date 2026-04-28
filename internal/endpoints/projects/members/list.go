package members

import (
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
) httplib.Response[[]schemas.ProjectMemberDetailResponse] {
	members, err := dblib.Queries().ListProjectMembersWithDetails(req.Ctx, httplib.Resolve[db.Project](req.Ctx).ID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return e.successResponse(members)
		}
		return httplib.ErrInternal[[]schemas.ProjectMemberDetailResponse](err)
	}
	return e.successResponse(members)
}

func (ListProjectMembersEndpoint) successResponse(members []db.ListProjectMembersWithDetailsRow) httplib.Response[[]schemas.ProjectMemberDetailResponse] {
	result := make([]schemas.ProjectMemberDetailResponse, len(members))
	for i, r := range members {
		result[i] = schemas.ProjectMemberDetailResponse{
			ID:      r.ProjectMember.ID,
			Project: r.ProjectMember.Project,
			User: schemas.ProjectMemberUserInfo{
				ID:    r.User.ID,
				Name:  r.User.Name,
				Email: r.User.Email,
			},
			Role: schemas.ProjectMemberRoleInfo{
				ID:                    r.ProjectRole.ID,
				Name:                  r.ProjectRole.Name,
				Permissions:           r.ProjectRole.Permissions,
				TaskPermissions:       r.ProjectRole.TaskPermissions,
				RepositoryPermissions: r.ProjectRole.RepositoryPermissions,
				PrPermissions:         r.ProjectRole.PrPermissions,
			},
			Status:    r.ProjectMember.Status,
			CreatedAt: r.ProjectMember.CreatedAt,
		}
	}
	return httplib.Response[[]schemas.ProjectMemberDetailResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Members retrieved"},
		Data:       result,
	}
}
