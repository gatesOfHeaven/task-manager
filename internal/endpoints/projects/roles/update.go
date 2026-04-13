package roles

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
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
	roleID, err := conv.ParseUUID(req.PathParams.RoleID)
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

	role, err := req.Db().UpdateProjectRole(context.Background(), db.UpdateProjectRoleParams{
		ID:              roleID,
		Name:            req.Body.Name,
		Permissions:     perms,
		TaskPermissions: taskPerms,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Role not found"}}
		}
		return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.ProjectRoleResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role updated"},
		Data: schemas.ProjectRoleResponse{
			ID:          role.ID,
			Project:     role.Project,
			Name:        role.Name,
			Permissions: role.Permissions,
			CreatedAt:   role.CreatedAt,
		},
	}
}
