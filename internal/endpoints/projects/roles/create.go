package roles

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreateProjectRoleEndpoint struct{}

func (CreateProjectRoleEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/roles"
}
func (CreateProjectRoleEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateProjectRoleEndpoint) GetSummary() string { return "Create a project role" }

func (CreateProjectRoleEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateProjectRoleBody, pkg.None],
) httplib.Response[schemas.ProjectRoleResponse] {
	perms := make([]db.ProjectPermission, 0, len(req.Body.Permissions))
	for _, p := range req.Body.Permissions {
		perms = append(perms, db.ProjectPermission(p))
	}
	taskPerms := make([]db.TaskPermission, 0, len(req.Body.TaskPermissions))
	for _, p := range req.Body.TaskPermissions {
		taskPerms = append(taskPerms, db.TaskPermission(p))
	}
	repoPerms := make([]db.RepositoryPermission, 0, len(req.Body.RepositoryPermissions))
	for _, p := range req.Body.RepositoryPermissions {
		repoPerms = append(repoPerms, db.RepositoryPermission(p))
	}
	prPerms := make([]db.PrPermission, 0, len(req.Body.PrPermissions))
	for _, p := range req.Body.PrPermissions {
		prPerms = append(prPerms, db.PrPermission(p))
	}

	role, err := dblib.Queries().CreateProjectRole(req.Ctx, db.CreateProjectRoleParams{
		Project:               httplib.Resolve[db.Project](req.Ctx).ID,
		Name:                  req.Body.Name,
		Permissions:           perms,
		TaskPermissions:       taskPerms,
		RepositoryPermissions: repoPerms,
		PrPermissions:         prPerms,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectRoleResponse](err)
	}

	return httplib.Response[schemas.ProjectRoleResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role created"},
		Data: schemas.ProjectRoleResponse{
			ID:                    role.ID,
			Project:               role.Project,
			Name:                  role.Name,
			Permissions:           role.Permissions,
			TaskPermissions:       role.TaskPermissions,
			RepositoryPermissions: role.RepositoryPermissions,
			PrPermissions:         role.PrPermissions,
			CreatedAt:             role.CreatedAt,
		},
	}
}
