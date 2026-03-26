package endpoints

import (
	"task-manager/internal/db"
	"task-manager/internal/endpoints/auth"
	"task-manager/internal/endpoints/gitlab"
	"task-manager/internal/endpoints/organizations"
	orgmembers "task-manager/internal/endpoints/organizations/members"
	orgroles "task-manager/internal/endpoints/organizations/roles"
	"task-manager/internal/endpoints/projects"
	projmembers "task-manager/internal/endpoints/projects/members"
	projroles "task-manager/internal/endpoints/projects/roles"
	"task-manager/internal/middlewares"
	"task-manager/pkg/httplib"

	"github.com/fasthttp/router"
)

func Init(r *router.Router) {
	// ── Legacy / Keycloak ─────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, auth.AuthByOTPEndpoint{}, middlewares.WithDefaultMiddlewares())
	httplib.RegisterEndpoint(r, auth.RefreshTokensEndpoint{}, middlewares.WithDefaultMiddlewares())
	httplib.RegisterEndpoint(r, gitlab.WebhooksPushEndpoint{}, middlewares.WithDefaultMiddlewares())
	httplib.RegisterEndpoint(r, gitlab.WebhooksMergeRequestEndpoint{}, middlewares.WithDefaultMiddlewares())

	// ── Auth (public) ─────────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, auth.RegisterEndpoint{}, middlewares.WithDefaultMiddlewares())
	httplib.RegisterEndpoint(r, auth.LoginEndpoint{}, middlewares.WithDefaultMiddlewares())
	httplib.RegisterEndpoint(r, auth.RefreshEndpoint{}, middlewares.WithDefaultMiddlewares())
	httplib.RegisterEndpoint(r, auth.LogoutEndpoint{}, middlewares.WithDefaultMiddlewares())

	// ── Organizations ─────────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, organizations.ListOrgsEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
	))
	httplib.RegisterEndpoint(r, organizations.CreateOrgEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
	))
	httplib.RegisterEndpoint(r, organizations.GetOrgEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead),
	))
	httplib.RegisterEndpoint(r, organizations.UpdateOrgEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate),
	))
	httplib.RegisterEndpoint(r, organizations.DeleteOrgEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgDelete),
	))

	// ── Organization Members ──────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, orgmembers.CreateMemberEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate),
	))
	httplib.RegisterEndpoint(r, orgmembers.ListMembersEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead),
	))
	httplib.RegisterEndpoint(r, orgmembers.UpdateMemberEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate),
	))
	httplib.RegisterEndpoint(r, orgmembers.DeleteMemberEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate),
	))

	// ── Organization Roles ────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, orgroles.ListRolesEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead),
	))
	httplib.RegisterEndpoint(r, orgroles.CreateRoleEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate),
	))

	// ── Projects ──────────────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, projects.CreateProjectEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgCreate),
	))
	httplib.RegisterEndpoint(r, projects.ListProjectsEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead),
	))
	httplib.RegisterEndpoint(r, projects.GetProjectEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead),
	))
	httplib.RegisterEndpoint(r, projects.UpdateProjectEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectUpdate),
	))
	httplib.RegisterEndpoint(r, projects.DeleteProjectEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectDelete),
	))

	// ── Project Members ───────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, projmembers.CreateProjectMemberEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectUpdate),
	))
	httplib.RegisterEndpoint(r, projmembers.ListProjectMembersEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead),
	))
	httplib.RegisterEndpoint(r, projmembers.UpdateProjectMemberEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectUpdate),
	))
	httplib.RegisterEndpoint(r, projmembers.DeleteProjectMemberEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectUpdate),
	))

	// ── Project Roles ─────────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, projroles.CreateProjectRoleEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectUpdate),
	))
	httplib.RegisterEndpoint(r, projroles.ListProjectRolesEndpoint{}, middlewares.WithDefaultMiddlewares(
		middlewares.AuthMiddleware(false),
		middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead),
	))
}
