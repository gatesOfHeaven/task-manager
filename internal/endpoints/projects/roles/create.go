package roles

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

type CreateProjectRoleEndpoint struct{}

func (CreateProjectRoleEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/roles"
}
func (CreateProjectRoleEndpoint) GetMethod() string  { return "POST" }
func (CreateProjectRoleEndpoint) GetSummary() string { return "Create a project role" }

func (CreateProjectRoleEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, schemas.CreateProjectRoleBody, pkg.None],
) httplib.Response[schemas.ProjectRoleResponse] {
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid project ID"}}
	}

	perms := make([]db.ProjectPermission, 0, len(req.Body.Permissions))
	for _, p := range req.Body.Permissions {
		perms = append(perms, db.ProjectPermission(p))
	}

	taskPerms := make([]db.TaskPermission, 0, len(req.Body.TaskPermissions))
	for _, p := range req.Body.TaskPermissions {
		taskPerms = append(taskPerms, db.TaskPermission(p))
	}

	role, err := db.New(dblib.DbCtx).CreateProjectRole(context.Background(), db.CreateProjectRoleParams{
		Project:         projectID,
		Name:            req.Body.Name,
		Permissions:     perms,
		TaskPermissions: taskPerms,
	})
	if err != nil {
		return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: err.Error()}}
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
