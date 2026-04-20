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

var projectMembershipMiddleware = httplib.Middleware{
	ID:            "project-membership",
	PreRequisites: []httplib.Middleware{authMiddleware},
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		req, valid := httplib.NewRequest[ProjectPathParams, pkg.None, pkg.None, pkg.None](ctx)
		if !valid {
			httplib.ErrUnprocessable[pkg.None]("Invalid project ID").Send(ctx)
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
			User:         httplib.Resolve[dtos.UserDTO](ctx).GetUUID(),
		})
		if err != nil {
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

func ProjectMembershipMiddleware() httplib.Middleware {
	return projectMembershipMiddleware
}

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
			orgID, err := dblib.ParseUUID(req.PathParams.OrgID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid organization ID").Send(ctx)
				return
			}

			forbiddenErrResponse := httplib.ErrForbidden[pkg.None]("Insufficient permissions")
			projectCtx, err := dblib.Queries().ProjectContext(ctx, db.ProjectContextParams{
				ID:   projectID,
				Organization: orgID,
				User: httplib.Resolve[dtos.UserDTO](ctx).GetUUID(),
			})
			if err != nil {
				forbiddenErrResponse.Send(ctx)
				return
			}

			if slices.Contains(projectCtx.ProjectRole.Permissions, permission) {
				httplib.Provide(ctx, projectCtx.Project)
				httplib.Provide(ctx, projectCtx.User)
				httplib.Provide(ctx, projectCtx.Organization)
				httplib.Provide(ctx, projectCtx.ProjectRole)
				httplib.Provide(ctx, projectCtx.ProjectMember)
				next(ctx)
				return
			}
			forbiddenErrResponse.Send(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[ProjectPathParams](op, "path")
		},
	}
}

type ProjectPathParams struct {
	OrgID     string `path:"orgId" validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
}
