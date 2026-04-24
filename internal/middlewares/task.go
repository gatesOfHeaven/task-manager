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
		PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[TaskPathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid path parameters").Send(ctx)
				return
			}
			taskID, err := dblib.ParseUUID(req.PathParams.TaskID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid task ID").Send(ctx)
				return
			}
			sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid sprint ID").Send(ctx)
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
			taskCtx, err := dblib.Queries().TaskContext(ctx, db.TaskContextParams{
				ID:           taskID,
				Sprint:       sprintID,
				Project:      projectID,
				Organization: orgID,
				User:         httplib.Resolve[db.User](ctx).ID,
			})
			if err != nil {
				forbiddenErrResponse.Send(ctx)
				return
			}

			if !slices.Contains(taskCtx.ProjectRole.TaskPermissions, permission) {
				forbiddenErrResponse.Send(ctx)
				return
			}

			httplib.Provide(ctx, taskCtx.Task)
			httplib.Provide(ctx, taskCtx.Sprint)
			httplib.Provide(ctx, taskCtx.Project)
			httplib.Provide(ctx, taskCtx.User)
			httplib.Provide(ctx, taskCtx.Organization)
			httplib.Provide(ctx, taskCtx.ProjectRole)
			httplib.Provide(ctx, taskCtx.ProjectMember)
			next(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[TaskPathParams](op, "path")
		},
	}
}

func ProjectSprintTaskPermissionMiddleware(permission db.TaskPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("project-sprint-task-%s", permission),
		PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[SprintTaskPathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid path parameters").Send(ctx)
				return
			}
			sprintID, err := dblib.ParseUUID(req.PathParams.SprintID)
			if err != nil {
				httplib.ErrUnprocessable[pkg.None]("Invalid sprint ID").Send(ctx)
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
			sprintCtx, err := dblib.Queries().SprintTaskContext(ctx, db.SprintTaskContextParams{
				ID:           sprintID,
				Project:      projectID,
				Organization: orgID,
				User:         httplib.Resolve[db.User](ctx).ID,
			})
			if err != nil {
				forbiddenErrResponse.Send(ctx)
				return
			}

			if !slices.Contains(sprintCtx.ProjectRole.TaskPermissions, permission) {
				forbiddenErrResponse.Send(ctx)
				return
			}

			httplib.Provide(ctx, sprintCtx.Sprint)
			httplib.Provide(ctx, sprintCtx.Project)
			httplib.Provide(ctx, sprintCtx.User)
			httplib.Provide(ctx, sprintCtx.Organization)
			httplib.Provide(ctx, sprintCtx.ProjectRole)
			httplib.Provide(ctx, sprintCtx.ProjectMember)
			next(ctx)
		},
		OpenApi: func(op *openapi3.Operation) {
			httplib.DocParamsFromStruct[SprintTaskPathParams](op, "path")
		},
	}
}

type TaskPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	SprintID  string `path:"sprintId"  validate:"required,uuid"`
	TaskID    string `path:"taskId"    validate:"required,uuid"`
}

type SprintTaskPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	SprintID  string `path:"sprintId"  validate:"required,uuid"`
}