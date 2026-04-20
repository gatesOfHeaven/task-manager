package middlewares

import (
	"fmt"
	"slices"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
)

// organizationMembershipMiddleware loads the org context and verifies membership
// without checking any specific permission.
var organizationMembershipMiddleware = httplib.Middleware{
	ID:            "organization-membership",
	PreRequisites: []httplib.Middleware{authMiddleware},
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		req, valid := httplib.NewRequest[OrganizationPathParams, pkg.None, pkg.None, pkg.None](ctx)
		if !valid {
			httplib.ErrUnprocessable[pkg.None]("Invalid organization ID").Send(ctx)
			return
		}
		orgID, err := dblib.ParseUUID(req.PathParams.OrgID)
		if err != nil {
			httplib.ErrUnprocessable[pkg.None]("Invalid organization ID").Send(ctx)
			return
		}

		orgCtx, err := dblib.Queries().OrganizationContext(ctx, db.OrganizationContextParams{
			ID:   orgID,
			User: httplib.Resolve[dtos.UserDTO](ctx).GetUUID(),
		})
		if err != nil {
			httplib.ErrForbidden[pkg.None]("No access").Send(ctx)
			return
		}

		httplib.Provide(ctx, orgCtx.Organization)
		httplib.Provide(ctx, orgCtx.OrganizationMember)
		httplib.Provide(ctx, orgCtx.OrganizationRole)
		httplib.Provide(ctx, orgCtx.User)
		next(ctx)
	},
	OpenApi: func(op *openapi3.Operation) {
		httplib.DocParamsFromStruct[OrganizationPathParams](op, "path")
	},
}

func OrganizationPermissionMiddleware(permission db.OrgPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("organization-%s", permission),
		PreRequisites: []httplib.Middleware{organizationMembershipMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			if slices.Contains(httplib.Resolve[db.OrganizationRole](ctx).OrgPermissions, permission) {
				next(ctx)
				return
			}
			httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
		},
	}
}

type OrganizationPathParams struct {
	OrgID string `path:"orgId" validate:"required,uuid"`
}

// OrganizationMembershipMiddleware returns the organization membership middleware
// that verifies the user is an organization member without checking specific permissions
func OrganizationMembershipMiddleware() httplib.Middleware {
	return organizationMembershipMiddleware
}
