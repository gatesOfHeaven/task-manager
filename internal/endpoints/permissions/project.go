package permissions

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

var projectPermissions = []db.ProjectPermission{
	db.ProjectPermissionProjectCreate,
	db.ProjectPermissionProjectRead,
	db.ProjectPermissionProjectUpdate,
	db.ProjectPermissionProjectDelete,
}

type ListProjectPermissionsEndpoint struct{}

func (ListProjectPermissionsEndpoint) GetPath() string    { return "/api/v1/permissions/project" }
func (ListProjectPermissionsEndpoint) GetMethod() string  { return "GET" }
func (ListProjectPermissionsEndpoint) GetSummary() string { return "List available project permissions" }

func (ListProjectPermissionsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]db.ProjectPermission] {
	return httplib.Response[[]db.ProjectPermission]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Project permissions retrieved"},
		Data:       projectPermissions,
	}
}
