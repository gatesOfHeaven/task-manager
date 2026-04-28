package roles

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListProjectRolesEndpoint struct{}

func (ListProjectRolesEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/roles"
}
func (ListProjectRolesEndpoint) GetMethod() string  { return http.MethodGet }
func (ListProjectRolesEndpoint) GetSummary() string { return "List project roles" }

func (ListProjectRolesEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.ProjectRoleResponse] {
	roleList, err := dblib.Queries().ListProjectRoles(req.Ctx, httplib.Resolve[db.Project](req.Ctx).ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.ProjectRoleResponse](err)
	}

	result := make([]schemas.ProjectRoleResponse, len(roleList))
	for i, r := range roleList {
		result[i] = schemas.ProjectRoleResponse{
			ID:                    r.ID,
			Project:               r.Project,
			Name:                  r.Name,
			Permissions:           r.Permissions,
			TaskPermissions:       r.TaskPermissions,
			RepositoryPermissions: r.RepositoryPermissions,
			PrPermissions:         r.PrPermissions,
			CreatedAt:             r.CreatedAt,
		}
	}

	return httplib.Response[[]schemas.ProjectRoleResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Roles retrieved"},
		Data:       result,
	}
}
