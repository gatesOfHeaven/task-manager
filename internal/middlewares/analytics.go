package middlewares

import (
	"slices"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
)

// AnalyticsProjectPermissionMiddleware allows callers with either project:read
// (as a project member) or org:statistics (as an org member) to proceed.
// Both paths provide db.Project and db.Organization to the context.
var AnalyticsProjectPermissionMiddleware = httplib.Middleware{
	ID:            "analytics-project-permission",
	PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		req, valid := httplib.NewRequest[ProjectPathParams, pkg.None, pkg.None, pkg.None](ctx)
		if !valid {
			httplib.ErrUnprocessable[pkg.None]("Invalid IDs").Send(ctx)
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

		userID := httplib.Resolve[db.User](ctx).ID

		// Path 1: project membership with project:read
		projectCtx, err := dblib.Queries().ProjectContext(ctx, db.ProjectContextParams{
			ID:           projectID,
			Organization: orgID,
			User:         userID,
		})
		if err == nil && slices.Contains(projectCtx.ProjectRole.Permissions, db.ProjectPermissionProjectRead) {
			httplib.Provide(ctx, projectCtx.Project)
			httplib.Provide(ctx, projectCtx.Organization)
			httplib.Provide(ctx, projectCtx.ProjectRole)
			httplib.Provide(ctx, projectCtx.ProjectMember)
			httplib.Provide(ctx, projectCtx.User)
			next(ctx)
			return
		}

		// Path 2: org membership with org:statistics
		orgCtx, err := dblib.Queries().OrganizationContext(ctx, db.OrganizationContextParams{
			ID:   orgID,
			User: userID,
		})
		if err != nil || !slices.Contains(orgCtx.OrganizationRole.OrgPermissions, db.OrgPermissionOrgStatistics) {
			httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
			return
		}

		// Fetch the project separately so handlers always have db.Project in context
		project, err := dblib.Queries().GetProjectByID(ctx, projectID)
		if err != nil {
			httplib.ErrNotFound[pkg.None]("Project not found").Send(ctx)
			return
		}
		// Verify project belongs to this org
		if project.Organization != orgID {
			httplib.ErrNotFound[pkg.None]("Project not found").Send(ctx)
			return
		}

		httplib.Provide(ctx, project)
		httplib.Provide(ctx, orgCtx.Organization)
		httplib.Provide(ctx, orgCtx.OrganizationRole)
		httplib.Provide(ctx, orgCtx.OrganizationMember)
		httplib.Provide(ctx, orgCtx.User)
		next(ctx)
	},
	OpenApi: func(op *openapi3.Operation) {
		httplib.DocParamsFromStruct[ProjectPathParams](op, "path")
	},
}
