package endpoints

import (
	"task-manager/internal/db"
	"task-manager/internal/endpoints/auth"
	"task-manager/internal/endpoints/gitlab"
	"task-manager/internal/endpoints/organizations"
	"task-manager/internal/endpoints/permissions"
	orgmembers "task-manager/internal/endpoints/organizations/members"
	orgroles "task-manager/internal/endpoints/organizations/roles"
	"task-manager/internal/endpoints/projects"
	projmembers "task-manager/internal/endpoints/projects/members"
	projroles "task-manager/internal/endpoints/projects/roles"
	"task-manager/pkg/httplib"
	"task-manager/pkg/middleware"

	"github.com/fasthttp/router"
)

func Init(r *router.Router) {
	// ── Permissions ───────────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, permissions.ListOrgPermissionsEndpoint{})
	httplib.RegisterEndpoint(r, permissions.ListProjectPermissionsEndpoint{})

	// ── Legacy / Keycloak ─────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, auth.AuthByOTPEndpoint{})
	httplib.RegisterEndpoint(r, gitlab.WebhooksPushEndpoint{})
	httplib.RegisterEndpoint(r, gitlab.WebhooksMergeRequestEndpoint{})

	// ── Auth (public) ─────────────────────────────────────────────────────────
	httplib.RegisterEndpoint(r, auth.RegisterEndpoint{})
	httplib.RegisterEndpoint(r, auth.LoginEndpoint{})
	httplib.RegisterEndpoint(r, auth.RefreshEndpoint{})
	httplib.RegisterEndpoint(r, auth.LogoutEndpoint{})
	httplib.RegisterEndpoint(r, auth.VerifyEmailEndpoint{})
	httplib.RegisterEndpoint(r, auth.ResendVerificationEndpoint{})

	// ── Organizations ─────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, organizations.ListOrgsEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, organizations.CreateOrgEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, organizations.GetOrgEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, organizations.UpdateOrgEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgPermission(db.OrgPermissionOrgUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, organizations.DeleteOrgEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgPermission(db.OrgPermissionOrgDelete),
	)

	// ── Organization Members ──────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, orgmembers.CreateMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgPermission(db.OrgPermissionOrgUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, orgmembers.ListMembersEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, orgmembers.UpdateMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgPermission(db.OrgPermissionOrgUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, orgmembers.DeleteMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgPermission(db.OrgPermissionOrgUpdate),
	)

	// ── Organization Roles ────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, orgroles.ListRolesEndpoint{},
		middleware.RequireAuth,
		middleware.RequireAnyOrgPermission(
			db.OrgPermissionOrgCreate,
			db.OrgPermissionOrgUpdate,
			db.OrgPermissionOrgDelete,
		),
	)
	httplib.RegisterProtectedEndpoint(r, orgroles.CreateRoleEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgPermission(db.OrgPermissionOrgUpdate),
	)

	// ── Projects ──────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, projects.CreateProjectEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgPermission(db.OrgPermissionOrgCreate),
	)
	httplib.RegisterProtectedEndpoint(r, projects.ListProjectsEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, projects.GetProjectEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, projects.UpdateProjectEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, projects.DeleteProjectEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectDelete),
	)

	// ── Project Members ───────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, projmembers.CreateProjectMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, projmembers.ListProjectMembersEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectRead),
	)
	httplib.RegisterProtectedEndpoint(r, projmembers.UpdateProjectMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, projmembers.DeleteProjectMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectUpdate),
	)

	// ── Project Roles ─────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, projroles.CreateProjectRoleEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, projroles.ListProjectRolesEndpoint{},
		middleware.RequireAuth,
		middleware.RequireAnyProjectPermission(
			db.ProjectPermissionProjectCreate,
			db.ProjectPermissionProjectUpdate,
			db.ProjectPermissionProjectDelete,
		),
	)
}
