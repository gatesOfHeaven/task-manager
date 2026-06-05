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

var docFileMiddleware = httplib.Middleware{
	ID:            "doc-file",
	PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		req, valid := httplib.NewRequest[docFilePathParams, pkg.None, pkg.None, pkg.None](ctx)
		if !valid {
			httplib.ErrUnprocessable[pkg.None]("Invalid path params").Send(ctx)
			return
		}
		fileID, err := dblib.ParseUUID(req.PathParams.FileID)
		if err != nil {
			httplib.ErrUnprocessable[pkg.None]("Invalid file ID").Send(ctx)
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

		fileCtx, err := dblib.Queries().DocFileContext(ctx, db.DocFileContextParams{
			ID:           fileID,
			Project:      projectID,
			Organization: orgID,
			User:         httplib.Resolve[db.User](ctx).ID,
		})
		if err != nil {
			httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
			return
		}

		httplib.Provide(ctx, fileCtx.DocFile)
		httplib.Provide(ctx, fileCtx.DocDirectory)
		httplib.Provide(ctx, fileCtx.Project)
		httplib.Provide(ctx, fileCtx.Organization)
		httplib.Provide(ctx, fileCtx.ProjectMember)
		httplib.Provide(ctx, fileCtx.ProjectRole)
		httplib.Provide(ctx, fileCtx.User)
		next(ctx)
	},
	OpenApi: func(op *openapi3.Operation) {
		httplib.DocParamsFromStruct[docFilePathParams](op, "path")
	},
}

func DocFileMiddleware() httplib.Middleware {
	return docFileMiddleware
}

func DocFilePermissionMiddleware(permission db.ProjectPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("doc-file-%s", permission),
		PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[docFilePathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid path params").Send(ctx)
				return
			}
			fileID, err := dblib.ParseUUID(req.PathParams.FileID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid file ID").Send(ctx)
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

			fileCtx, err := dblib.Queries().DocFileContext(ctx, db.DocFileContextParams{
				ID:           fileID,
				Project:      projectID,
				Organization: orgID,
				User:         httplib.Resolve[db.User](ctx).ID,
			})
			if err != nil {
				httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
				return
			}

			if !slices.Contains(fileCtx.ProjectRole.Permissions, permission) {
				httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
				return
			}

			httplib.Provide(ctx, fileCtx.DocFile)
			httplib.Provide(ctx, fileCtx.DocDirectory)
			httplib.Provide(ctx, fileCtx.Project)
			httplib.Provide(ctx, fileCtx.Organization)
			httplib.Provide(ctx, fileCtx.ProjectMember)
			httplib.Provide(ctx, fileCtx.ProjectRole)
			httplib.Provide(ctx, fileCtx.User)
			next(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[docFilePathParams](op, "path")
		},
	}
}

type docFilePathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	FileID    string `path:"fileId"    validate:"required,uuid"`
}
