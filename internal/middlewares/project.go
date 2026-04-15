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

func ProjectPermissionMiddleware(permission db.ProjectPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("project-%s", permission),
		PreRequisites: []httplib.Middleware{authMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[ProjectPathParams, pkg.None, pkg.None, pkg.None](ctx)
			unprocessableEntityRes := httplib.ErrUnprocessable[pkg.None]("Invalid project ID")
			if !valid {
				unprocessableEntityRes.Send(ctx)
				return
			}
			projectID, err := dblib.ParseUUID(req.PathParams.ProjectID)
			if err != nil {
				unprocessableEntityRes.Send(ctx)
				return
			}

			forbiddenErrResponse := httplib.ErrForbidden[pkg.None]("Insufficient permissions")
			projectCtx, err := dblib.Queries().ProjectContext(ctx, db.ProjectContextParams{
				ID:   projectID,
				User: httplib.Resolve[dtos.UserDTO](ctx).GetUUID(),
			})
			if err != nil {
				forbiddenErrResponse.Send(ctx)
				return
			}

			for _, p := range projectCtx.ProjectRole.Permissions {
				if p == permission {
					httplib.Provide(ctx, projectCtx.Project)
					httplib.Provide(ctx, projectCtx.User)
					next(ctx)
					return
				}
			}
			forbiddenErrResponse.Send(ctx)

		},
	}
}

type ProjectPathParams struct {
	ProjectID string `path:"projectId" validate:"required,uuid"`
}
