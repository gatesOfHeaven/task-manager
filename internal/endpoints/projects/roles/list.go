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

type ListProjectRolesEndpoint struct{}

func (ListProjectRolesEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/roles"
}
func (ListProjectRolesEndpoint) GetMethod() string  { return "GET" }
func (ListProjectRolesEndpoint) GetSummary() string { return "List project roles" }

func (ListProjectRolesEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.ProjectRoleResponse] {
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[[]schemas.ProjectRoleResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid project ID"}}
	}

	roleList, err := db.New(dblib.DbCtx).ListProjectRoles(context.Background(), projectID)
	if err != nil {
		return httplib.Response[[]schemas.ProjectRoleResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.ProjectRoleResponse, len(roleList))
	for i, r := range roleList {
		result[i] = schemas.ProjectRoleResponse{
			ID:          r.ID,
			Project:     r.Project,
			Name:        r.Name,
			Permissions: r.Permissions,
			TaskPermissions: r.TaskPermissions,
			CreatedAt:   r.CreatedAt,
		}
	}

	return httplib.Response[[]schemas.ProjectRoleResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Roles retrieved"},
		Data:       result,
	}
}
