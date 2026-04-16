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

func OrganizationPermissionMiddleware(permission db.OrgPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("organization-%s", permission),
		PreRequisites: []httplib.Middleware{authMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[OrganizationPathParams, pkg.None, pkg.None, pkg.None](ctx)
			unprocessableEntityRes := httplib.ErrUnprocessable[pkg.None]("Invalid organization ID")
			if !valid {
				unprocessableEntityRes.Send(ctx)
				return
			}
			orgID, err := dblib.ParseUUID(req.PathParams.OrgID)
			if err != nil {
				unprocessableEntityRes.Send(ctx)
				return
			}

			forbiddenErrResponse := httplib.ErrForbidden[pkg.None]("Insufficient permissions")
			orgCtx, err := dblib.Queries().OrganizationContext(ctx, db.OrganizationContextParams{
				ID:   orgID,
				User: httplib.Resolve[dtos.UserDTO](ctx).GetUUID(),
			})
			if err != nil {
				forbiddenErrResponse.Send(ctx)
				return
			}

			if slices.Contains(orgCtx.OrganizationRole.OrgPermissions, permission) {
				httplib.Provide(ctx, orgCtx.Organization)
				httplib.Provide(ctx, orgCtx.OrganizationRole)
				httplib.Provide(ctx, orgCtx.User)
				next(ctx)
				return
			}
			forbiddenErrResponse.Send(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[OrganizationPathParams](op, "path")
		},
	}
}

type OrganizationPathParams struct {
	OrgID string `path:"orgId" validate:"required,uuid"`
}
