package endpoints

import (
	"task-manager/internal/db"
	"task-manager/internal/endpoints/auth"
	"task-manager/internal/endpoints/gitlab"
	"task-manager/internal/endpoints/organizations"
	orgmembers "task-manager/internal/endpoints/organizations/members"
	orgroles "task-manager/internal/endpoints/organizations/roles"
	"task-manager/internal/endpoints/permissions"
	"task-manager/internal/endpoints/projects"
	projmembers "task-manager/internal/endpoints/projects/members"
	projrepos "task-manager/internal/endpoints/projects/repositories"
	projroles "task-manager/internal/endpoints/projects/roles"
	sprinttasks "task-manager/internal/endpoints/projects/sprints/tasks"
	"task-manager/internal/endpoints/users"
	"task-manager/internal/middlewares"
	"task-manager/pkg/httplib"

	"github.com/fasthttp/router"
)

func Init(r *router.Router) {
	// ── Users ─────────────────────────────────────────────────────────────────
	set(r, users.GetUserMeEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, users.SearchUsersEndpoint{}, middlewares.AuthInDBMiddleware)

	// ── Permissions ───────────────────────────────────────────────────────────
	set(r, permissions.ListOrgPermissionsEndpoint{})
	set(r, permissions.ListProjectPermissionsEndpoint{})

	// ── Legacy / Keycloak ─────────────────────────────────────────────────────
	set(r, auth.AuthByOTPEndpoint{})
	set(r, auth.MeEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, auth.RefreshTokensEndpoint{})
	set(r, auth.LogoutEndpoint{})

	// ── GitLab Webhooks ───────────────────────────────────────────────────────
	set(r, gitlab.WebhooksPushEndpoint{})
	set(r, gitlab.WebhooksMergeRequestEndpoint{})

	// ── Organizations ─────────────────────────────────────────────────────────
	set(r, organizations.ListOrgsEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, organizations.CreateOrgEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, organizations.GetOrgEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
	set(r, organizations.GetOrgMeEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
	set(r, organizations.UpdateOrgEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, organizations.DeleteOrgEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgDelete))

	// ── Organization Invites ──────────────────────────────────────────────────
	set(r, organizations.SendInviteEndpoint{}, middlewares.OrganizationMemberInvitationPermissionMiddleware(db.OrgMembersPermissionMembersInvite))
	set(r, organizations.AcceptInviteEndpoint{}, middlewares.AuthInDBMiddleware)

	// ── Organization Members ──────────────────────────────────────────────────
	set(r, orgmembers.CreateMemberEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, orgmembers.ListMembersEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
	set(r, orgmembers.UpdateMemberEndpoint{}, middlewares.OrganizationMemberPermissionMiddleware(db.OrgMembersPermissionMembersUpdate))
	set(r, orgmembers.DeleteMemberEndpoint{}, middlewares.OrganizationMemberPermissionMiddleware(db.OrgMembersPermissionMembersDelete))

	// ── Organization Roles ────────────────────────────────────────────────────
	set(r, orgroles.ListRolesEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
	set(r, orgroles.CreateRoleEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, orgroles.UpdateRoleEndpoint{}, middlewares.OrganizationRolePermissionMiddleware(db.OrgRolesPermissionRolesUpdate))
	set(r, orgroles.DeleteRoleEndpoint{}, middlewares.OrganizationRolePermissionMiddleware(db.OrgRolesPermissionRolesDelete))

	// ── Projects ──────────────────────────────────────────────────────────────
	set(r, projects.CreateProjectEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, projects.ListProjectsEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
	set(r, projects.GetProjectEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead))
	set(r, projects.GetProjectMeEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead))
	set(r, projects.UpdateProjectEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectUpdate))
	set(r, projects.DeleteProjectEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectDelete))

	// ── Project Repositories ──────────────────────────────────────────────────
	set(r, projrepos.CreateRepositoryEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageRepositories))
	set(r, projrepos.ListRepositoriesEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectReadRepositories))
	set(r, projrepos.GetRepositoryEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryRead))
	set(r, projrepos.UpdateRepositoryEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryUpdate))
	set(r, projrepos.DeleteRepositoryEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryDelete))

	// ── Project Members ───────────────────────────────────────────────────────
	set(r, projmembers.CreateProjectMemberEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageMembers))
	set(r, projmembers.ListProjectMembersEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead))
	set(r, projmembers.UpdateProjectMemberEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageMembers))
	set(r, projmembers.DeleteProjectMemberEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageMembers))

	// ── Project Roles ─────────────────────────────────────────────────────────
	set(r, projroles.CreateProjectRoleEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageRoles))
	set(r, projroles.ListProjectRolesEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead))
	set(r, projroles.UpdateProjectRoleEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageRoles))
	set(r, projroles.DeleteProjectRoleEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageRoles))

	// ── Sprint Tasks ──────────────────────────────────────────────────────────
	set(r, sprinttasks.CreateSprintTaskEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskCreate))
}

func set[P, Q, B, H, R any](r *router.Router, endpoint httplib.Endpoint[P, Q, B, H, R], mws ...httplib.Middleware) {
	httplib.RegisterEndpoint(r, endpoint, middlewares.WithDefaultMiddlewares(mws))
}
