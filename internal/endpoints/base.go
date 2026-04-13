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
	"task-manager/internal/endpoints/users"
	"task-manager/pkg/httplib"
	"task-manager/pkg/middleware"

	"github.com/fasthttp/router"
)

func Init(r *router.Router) {
	// ── Users ─────────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, users.GetUserMeEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, users.SearchUsersEndpoint{},
		middleware.RequireAuth,
	)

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
	httplib.RegisterProtectedEndpoint(r, organizations.GetOrgMeEndpoint{},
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

	// ── Organization Invites ──────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, organizations.SendInviteEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembersPermission(db.OrgMembersPermissionMembersInvite),
	)
	httplib.RegisterProtectedEndpoint(r, organizations.AcceptInviteEndpoint{},
		middleware.RequireAuth,
	)

	// ── Organization Members ──────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, orgmembers.CreateMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembersPermission(db.OrgMembersPermissionMembersInvite),
	)
	httplib.RegisterProtectedEndpoint(r, orgmembers.ListMembersEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, orgmembers.UpdateMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembersPermission(db.OrgMembersPermissionMembersUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, orgmembers.DeleteMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembersPermission(db.OrgMembersPermissionMembersDelete),
	)

	// ── Organization Roles ────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, orgroles.ListRolesEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, orgroles.CreateRoleEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgRolesPermission(db.OrgRolesPermissionRolesCreate),
	)
	httplib.RegisterProtectedEndpoint(r, orgroles.UpdateRoleEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgRolesPermission(db.OrgRolesPermissionRolesUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, orgroles.DeleteRoleEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgRolesPermission(db.OrgRolesPermissionRolesDelete),
	)

	// ── Projects ──────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, projects.CreateProjectEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgPermission(db.OrgPermissionOrgUpdate),
	)
	httplib.RegisterProtectedEndpoint(r, projects.ListProjectsEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, projects.GetProjectEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, projects.GetProjectMeEndpoint{},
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
		middleware.RequireProjectPermission(db.ProjectPermissionProjectManageMembers),
	)
	httplib.RegisterProtectedEndpoint(r, projmembers.ListProjectMembersEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectRead),
	)
	httplib.RegisterProtectedEndpoint(r, projmembers.UpdateProjectMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectManageMembers),
	)
	httplib.RegisterProtectedEndpoint(r, projmembers.DeleteProjectMemberEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectManageMembers),
	)

	// ── Project Roles ─────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, projroles.CreateProjectRoleEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectManageRoles),
	)
	httplib.RegisterProtectedEndpoint(r, projroles.ListProjectRolesEndpoint{},
		middleware.RequireAuth,
		middleware.RequireAnyProjectPermission(
			db.ProjectPermissionProjectRead,
			db.ProjectPermissionProjectManageRoles,
		),
	)
	httplib.RegisterProtectedEndpoint(r, projroles.UpdateProjectRoleEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectManageRoles),
	)
	httplib.RegisterProtectedEndpoint(r, projroles.DeleteProjectRoleEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectManageRoles),
	)
}
