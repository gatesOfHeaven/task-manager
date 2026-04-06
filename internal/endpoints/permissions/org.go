package permissions

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

var orgPermissions = []db.OrgPermission{
	db.OrgPermissionOrgCreate,
	db.OrgPermissionOrgRead,
	db.OrgPermissionOrgUpdate,
	db.OrgPermissionOrgDelete,
}

type ListOrgPermissionsEndpoint struct{}

func (ListOrgPermissionsEndpoint) GetPath() string    { return "/api/v1/permissions/org" }
func (ListOrgPermissionsEndpoint) GetMethod() string  { return "GET" }
func (ListOrgPermissionsEndpoint) GetSummary() string { return "List available org permissions" }

func (ListOrgPermissionsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]db.OrgPermission] {
	return httplib.Response[[]db.OrgPermission]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Org permissions retrieved"},
		Data:       orgPermissions,
	}
}
