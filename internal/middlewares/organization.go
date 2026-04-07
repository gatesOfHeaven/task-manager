package middlewares

import (
	"fmt"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/valyala/fasthttp"
)

func OrganizationPermissionMiddleware(permission db.OrgPermission) httplib.Middleware {
	return httplib.Middleware{
		ID: fmt.Sprintf("organization-%s", permission),
		PreRequisites: []httplib.Middleware{authMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			me := httplib.GetFromCtx[dtos.UserDTO](ctx)
			userID, err := dblib.ParseUUID(me.ID)
			if err != nil {
				httplib.ErrUnauthorized[pkg.None]("Unauthorized").Send(ctx)
				return
			}

			req, valid := httplib.NewRequest[OrganizationReqPathParams, pkg.None, pkg.None, pkg.None](ctx)
			unprocessableEntityRes := httplib.ErrUnprocessable[pkg.None]("Invalid organization ID")
			if !valid {
				unprocessableEntityRes.Send(ctx)
				return
			}
			orgID, err := dblib.ParseUUID(req.PathParams.OrgId)
			if err != nil {
				unprocessableEntityRes.Send(ctx)
				return
			}

			q := dblib.Queries()
			forbiddenErrResponse := httplib.ErrForbidden[pkg.None]("Insufficient permissions")
			orgCtx, err := q.OrganizationContext(ctx, db.OrganizationContextParams{ID: orgID, User: userID})
			if err != nil {
				forbiddenErrResponse.Send(ctx)
				return
			}

			for _, p := range orgCtx.OrganizationRole.Permissions {
				if p == permission {
					httplib.SaveToCtx(ctx, orgCtx.Organization)
					httplib.SaveToCtx(ctx, orgCtx.User)
					next(ctx)
					return
				}
			}
			forbiddenErrResponse.Send(ctx)
		},
	}
}

type OrganizationReqPathParams struct {
	OrgId string `path:"orgId" validate:"required,uuid"`
}
