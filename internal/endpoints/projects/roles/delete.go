package roles

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type DeleteProjectRoleEndpoint struct{}

func (DeleteProjectRoleEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/roles/{roleId}"
}
func (DeleteProjectRoleEndpoint) GetMethod() string  { return "DELETE" }
func (DeleteProjectRoleEndpoint) GetSummary() string { return "Delete a project role" }

func (DeleteProjectRoleEndpoint) Handle(
	req httplib.Request[schemas.ProjectRolePathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectRoleResponse] {
	roleID, err := conv.ParseUUID(req.PathParams.RoleID)
	if err != nil {
		return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid role ID"}}
	}

	role, err := req.Db().DeleteProjectRole(context.Background(), roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Role not found"}}
		}
		return httplib.Response[schemas.ProjectRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.ProjectRoleResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role deleted"},
		Data: schemas.ProjectRoleResponse{
			ID:          role.ID,
			Project:     role.Project,
			Name:        role.Name,
			Permissions: role.Permissions,
			CreatedAt:   role.CreatedAt,
		},
	}
}
