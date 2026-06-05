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

var docDirectoryMiddleware = httplib.Middleware{
	ID:            "doc-directory",
	PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		req, valid := httplib.NewRequest[docDirectoryPathParams, pkg.None, pkg.None, pkg.None](ctx)
		if !valid {
			httplib.ErrUnprocessable[pkg.None]("Invalid path params").Send(ctx)
			return
		}
		dirID, err := dblib.ParseUUID(req.PathParams.DirID)
		if err != nil {
			httplib.ErrUnprocessable[pkg.None]("Invalid directory ID").Send(ctx)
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

		dirCtx, err := dblib.Queries().DocDirectoryContext(ctx, db.DocDirectoryContextParams{
			ID:           dirID,
			Project:      projectID,
			Organization: orgID,
			User:         httplib.Resolve[db.User](ctx).ID,
		})
		if err != nil {
			httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
			return
		}

		httplib.Provide(ctx, dirCtx.DocDirectory)
		httplib.Provide(ctx, dirCtx.Project)
		httplib.Provide(ctx, dirCtx.Organization)
		httplib.Provide(ctx, dirCtx.ProjectMember)
		httplib.Provide(ctx, dirCtx.ProjectRole)
		httplib.Provide(ctx, dirCtx.User)
		next(ctx)
	},
	OpenApi: func(op *openapi3.Operation) {
		httplib.DocParamsFromStruct[docDirectoryPathParams](op, "path")
	},
}

func DocDirectoryMiddleware() httplib.Middleware {
	return docDirectoryMiddleware
}

func DocDirectoryPermissionMiddleware(permission db.ProjectPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("doc-directory-%s", permission),
		PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[docDirectoryPathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid path params").Send(ctx)
				return
			}
			dirID, err := dblib.ParseUUID(req.PathParams.DirID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid directory ID").Send(ctx)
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

			dirCtx, err := dblib.Queries().DocDirectoryContext(ctx, db.DocDirectoryContextParams{
				ID:           dirID,
				Project:      projectID,
				Organization: orgID,
				User:         httplib.Resolve[db.User](ctx).ID,
			})
			if err != nil {
				httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
				return
			}

			if !slices.Contains(dirCtx.ProjectRole.Permissions, permission) {
				httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
				return
			}

			httplib.Provide(ctx, dirCtx.DocDirectory)
			httplib.Provide(ctx, dirCtx.Project)
			httplib.Provide(ctx, dirCtx.Organization)
			httplib.Provide(ctx, dirCtx.ProjectMember)
			httplib.Provide(ctx, dirCtx.ProjectRole)
			httplib.Provide(ctx, dirCtx.User)
			next(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[docDirectoryPathParams](op, "path")
		},
	}
}

type docDirectoryPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	DirID     string `path:"dirId"     validate:"required,uuid"`
}
