package roles

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UpdateProjectRoleEndpoint struct{}

func (UpdateProjectRoleEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/roles/{roleId}"
}
func (UpdateProjectRoleEndpoint) GetMethod() string  { return "PATCH" }
func (UpdateProjectRoleEndpoint) GetSummary() string { return "Update a project role" }

func (UpdateProjectRoleEndpoint) Handle(
	req httplib.Request[schemas.ProjectRolePathParams, pkg.None, schemas.UpdateProjectRoleBody, pkg.None],
) httplib.Response[schemas.ProjectRoleResponse] {
	roleID, err := dblib.ParseUUID(req.PathParams.RoleID)
	if err != nil {
		return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid role ID"}}
	}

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

	role, err := dblib.Queries().UpdateProjectRole(req.Ctx, db.UpdateProjectRoleParams{
		ID:                    roleID,
		Name:                  req.Body.Name,
		Permissions:           perms,
		TaskPermissions:       taskPerms,
		RepositoryPermissions: repoPerms,
		PrPermissions:         prPerms,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Role not found"}}
		}
		return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.ProjectRoleResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role updated"},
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
