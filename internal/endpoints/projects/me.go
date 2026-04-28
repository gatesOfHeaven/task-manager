package projects

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type GetProjectMeEndpoint struct{}

func (GetProjectMeEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/me"
}
func (GetProjectMeEndpoint) GetMethod() string { return "GET" }
func (GetProjectMeEndpoint) GetSummary() string {
	return "Get current user's role and permissions in a project"
}

func (GetProjectMeEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectMemberMeResponse] {
	role := httplib.Resolve[db.ProjectRole](req.Ctx)

	return httplib.Response[schemas.ProjectMemberMeResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data: schemas.ProjectMemberMeResponse{
			Role:                  role.Name,
			Permissions:           role.Permissions,
			TaskPermissions:       role.TaskPermissions,
			RepositoryPermissions: role.RepositoryPermissions,
			PrPermissions:         role.PrPermissions,
		},
	}
}
