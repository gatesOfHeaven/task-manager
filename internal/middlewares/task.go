package middlewares

import (
	"fmt"
	"slices"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/getkin/kin-openapi/openapi3"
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

func ProjectTaskCommentPermissionMiddleware() httplib.Middleware {
	return httplib.Middleware{
		ID:            "project-task-comment",
		PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[ProjectPathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid path parameters").Send(ctx)
				return
			}
			projectID, err := dblib.ParseUUID(req.PathParams.ProjectID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid project ID").Send(ctx)
				return
			}
			orgID, err := dblib.ParseUUID(req.PathParams.OrgID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid organization ID").Send(ctx)
				return
			}

			forbiddenErrResponse := httplib.ErrForbidden[pkg.None]("Insufficient permissions")
			projectCtx, err := dblib.Queries().ProjectContext(ctx, db.ProjectContextParams{
				ID:           projectID,
				Organization: orgID,
				User:         httplib.Resolve[db.User](ctx).ID,
			})
			if err != nil {
				forbiddenErrResponse.Send(ctx)
				return
			}

			hasProjectRead := slices.Contains(projectCtx.ProjectRole.Permissions, db.ProjectPermissionProjectRead)
			hasTaskRead := slices.Contains(projectCtx.ProjectRole.TaskPermissions, db.TaskPermissionTaskRead)
			if !hasProjectRead && !hasTaskRead {
				forbiddenErrResponse.Send(ctx)
				return
			}

			httplib.Provide(ctx, projectCtx.Project)
			httplib.Provide(ctx, projectCtx.User)
			httplib.Provide(ctx, projectCtx.Organization)
			httplib.Provide(ctx, projectCtx.ProjectRole)
			httplib.Provide(ctx, projectCtx.ProjectMember)
			next(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[ProjectPathParams](op, "path")
		},
	}
}