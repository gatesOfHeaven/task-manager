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
		ID: fmt.Sprintf("project-%s", permission),
		PreRequisites: []httplib.Middleware{authMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			me := httplib.GetFromCtx[dtos.UserDTO](ctx)
			userID, err := dblib.ParseUUID(me.ID)
			if err != nil {
				httplib.ErrUnauthorized[pkg.None]("Unauthorized").Send(ctx)
				return
			}

			req, valid := httplib.NewRequest[ProjectReqPathParams, pkg.None, pkg.None, pkg.None](ctx)
			unprocessableEntityRes := httplib.ErrUnprocessable[pkg.None]("Invalid project ID")
			if !valid {
				unprocessableEntityRes.Send(ctx)
				return
			}
			projectID, err := dblib.ParseUUID(req.PathParams.ProjectId)
			if err != nil {
				unprocessableEntityRes.Send(ctx)
				return
			}

			q := dblib.Queries()
			forbiddenErrResponse := httplib.ErrForbidden[pkg.None]("Insufficient permissions")
			projectCtx, err := q.ProjectContext(ctx, db.ProjectContextParams{ID: projectID, User: userID})
			if err != nil {
				forbiddenErrResponse.Send(ctx)
				return
			}

			for _, p := range projectCtx.ProjectRole.Permissions {
				if p == permission {
					httplib.SaveToCtx(ctx, projectCtx.Project)
					httplib.SaveToCtx(ctx, projectCtx.User)
					next(ctx)
					return
				}
			}
			forbiddenErrResponse.Send(ctx)

		},
	}
}

type ProjectReqPathParams struct {
	ProjectId string `path:"projectId" validate:"required,uuid"`
}
