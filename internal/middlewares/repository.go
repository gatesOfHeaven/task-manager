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

func RepositoryPermissionMiddleware(permission db.RepositoryPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("repository-%s", permission),
		PreRequisites: []httplib.Middleware{authMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[RepositoryPathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid repository path params").Send(ctx)
				return
			}

			repoID, err := dblib.ParseUUID(req.PathParams.RepoID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid repository ID").Send(ctx)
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

			repoCtx, err := dblib.Queries().RepositoryContext(ctx, db.RepositoryContextParams{
				ID:           repoID,
				Project:      projectID,
				Organization: orgID,
				User:         httplib.Resolve[dtos.UserDTO](ctx).GetUUID(),
			})
			if err != nil {
				httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
				return
			}

			if !slices.Contains(repoCtx.ProjectRole.RepositoryPermissions, permission) {
				httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
				return
			}

			httplib.Provide(ctx, repoCtx.Repository)
			httplib.Provide(ctx, repoCtx.Project)
			httplib.Provide(ctx, repoCtx.Organization)
			httplib.Provide(ctx, repoCtx.ProjectMember)
			httplib.Provide(ctx, repoCtx.ProjectRole)
			httplib.Provide(ctx, repoCtx.User)
			next(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[RepositoryPathParams](op, "path")
		},
	}
}

type RepositoryPathParams struct {
	OrgID     string `path:"orgId" validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	RepoID    string `path:"repoId" validate:"required,uuid"`
}
