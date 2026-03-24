package roles

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreateRoleEndpoint struct{}

func (CreateRoleEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/roles" }
func (CreateRoleEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateRoleEndpoint) GetSummary() string { return "Create an organization role" }

func (CreateRoleEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateOrgRoleBody, pkg.None],
) httplib.Response[schemas.OrgRoleResponse] {
	perms := make([]db.OrgPermission, 0, len(req.Body.Permissions))
	for _, p := range req.Body.Permissions {
		var perm db.OrgPermission
		if err := perm.Scan(p); err != nil {
			return httplib.ErrUnprocessable[schemas.OrgRoleResponse]("invalid permission: " + p)
		}
		perms = append(perms, perm)
	}

	role, err := dblib.Queries().CreateOrganizationRole(req.Ctx, db.CreateOrganizationRoleParams{
		Organization: httplib.GetFromCtx[db.Organization](req.Ctx).ID,
		Name:         req.Body.Name,
		Permissions:  perms,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.OrgRoleResponse](err)
	}

	return httplib.Response[schemas.OrgRoleResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Role created"},
		Data: schemas.OrgRoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			Permissions: role.Permissions,
			CreatedAt:   role.CreatedAt,
		},
	}
}
