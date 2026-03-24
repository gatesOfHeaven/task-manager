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

	role, err := dblib.Queries().CreateProjectRole(req.Ctx, db.CreateProjectRoleParams{
		Project:     httplib.GetFromCtx[db.Project](req.Ctx).ID,
		Name:        req.Body.Name,
		Permissions: perms,
	})
	if err != nil {
		return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.ProjectRoleResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role created"},
		Data: schemas.ProjectRoleResponse{
			ID:          role.ID,
			Project:     role.Project,
			Name:        role.Name,
			Permissions: role.Permissions,
			CreatedAt:   role.CreatedAt,
		},
	}
}
