package permissions

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type OrgPermissionsResponse struct {
	OrgPermissions     []db.OrgPermission        `json:"org_permissions"`
	MembersPermissions []db.OrgMembersPermission `json:"members_permissions"`
	RolesPermissions   []db.OrgRolesPermission   `json:"roles_permissions"`
}

type ListOrgPermissionsEndpoint struct{}

func (ListOrgPermissionsEndpoint) GetPath() string    { return "/api/v1/permissions/org" }
func (ListOrgPermissionsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListOrgPermissionsEndpoint) GetSummary() string { return "List available org permissions" }

func (ListOrgPermissionsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[OrgPermissionsResponse] {
	return httplib.Response[OrgPermissionsResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Org permissions retrieved"},
		Data: OrgPermissionsResponse{
			OrgPermissions: []db.OrgPermission{
				db.OrgPermissionOrgRead,
				db.OrgPermissionOrgUpdate,
				db.OrgPermissionOrgDelete,
				db.OrgPermissionOrgStatistics,
			},
			MembersPermissions: []db.OrgMembersPermission{
				db.OrgMembersPermissionMembersInvite,
				db.OrgMembersPermissionMembersUpdate,
				db.OrgMembersPermissionMembersDelete,
			},
			RolesPermissions: []db.OrgRolesPermission{
				db.OrgRolesPermissionRolesCreate,
				db.OrgRolesPermissionRolesUpdate,
				db.OrgRolesPermissionRolesDelete,
			},
		},
	}
}
