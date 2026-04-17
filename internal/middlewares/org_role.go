package middlewares

import (
	"slices"
	"fmt"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
)

func OrganizationRolePermissionMiddleware(permission db.OrgRolesPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("organization-role-%s", permission),
		PreRequisites: []httplib.Middleware{authMiddleware},

		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[OrganizationRolePathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid IDs").Send(ctx)
				return
			}

			orgID, _ := dblib.ParseUUID(req.PathParams.OrgID)
			roleID, _ := dblib.ParseUUID(req.PathParams.RoleID)
			userID := httplib.Resolve[dtos.UserDTO](ctx).GetUUID()

			ctxData, err := dblib.Queries().OrganizationRoleContext(ctx, db.OrganizationRoleContextParams{
				ID:   orgID,
				User: userID,
				ID_2: roleID,
			})
			if err != nil {
				httplib.ErrForbidden[pkg.None]("No access").Send(ctx)
				return
			}

			if slices.Contains(ctxData.OrganizationRole.RolesPermissions, permission) {
				httplib.Provide(ctx, ctxData.Organization)
				httplib.Provide(ctx, ctxData.User)
				httplib.Provide(ctx, ctxData)
				next(ctx)
				return
			}
			httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[OrganizationRolePathParams](op, "path")
		},
	}
}

type OrganizationRolePathParams struct {
	OrgID  string `path:"orgId" validate:"required,uuid"`
	RoleID string `path:"roleId" validate:"required,uuid"`
}
