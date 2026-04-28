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

func PullRequestPermissionMiddleware(permission db.PrPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("pull-request-%s", permission),
		PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[PullRequestPathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid pull request path params").Send(ctx)
				return
			}

			orgID, err := dblib.ParseUUID(req.PathParams.OrgID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid organization ID").Send(ctx)
				return
			}
			projectID, err := dblib.ParseUUID(req.PathParams.ProjectID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid project ID").Send(ctx)
				return
			}
			repoID, err := dblib.ParseUUID(req.PathParams.RepoID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid repository ID").Send(ctx)
				return
			}
			prID, err := dblib.ParseUUID(req.PathParams.MrID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid merge request ID").Send(ctx)
				return
			}

			prCtx, err := dblib.Queries().PullRequestContext(ctx, db.PullRequestContextParams{
				Organization: orgID,
				ID:           projectID,
				ID_2:         repoID,
				ID_3:         prID,
				User:         httplib.Resolve[db.User](ctx).ID,
			})
			if err != nil {
				httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
				return
			}

			if !slices.Contains(prCtx.ProjectRole.PrPermissions, permission) {
				httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
				return
			}

			httplib.Provide(ctx, prCtx.PullRequest)
			httplib.Provide(ctx, prCtx.Repository)
			httplib.Provide(ctx, prCtx.Project)
			httplib.Provide(ctx, prCtx.ProjectRole)
			next(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[PullRequestPathParams](op, "path")
		},
	}
}

type PullRequestPathParams struct {
	OrgID     string `path:"orgId" validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	RepoID    string `path:"repoId" validate:"required,uuid"`
	MrID      string `path:"mrId" validate:"required,uuid"`
}
