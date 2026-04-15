package middlewares

import (
	"fmt"
	"slices"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/httplib"

	"github.com/valyala/fasthttp"
)

func ProjectTaskPermissionMiddleware(permission db.TaskPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("project-task-%s", permission),
		PreRequisites: []httplib.Middleware{ProjectPermissionMiddleware(db.ProjectPermissionProjectRead)},

		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			if slices.Contains(httplib.Resolve[db.ProjectRole](ctx).TaskPermissions, permission) {
				next(ctx)
				return
			}
			httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
		},
	}
}