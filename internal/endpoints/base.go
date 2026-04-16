package endpoints

import (
	"task-manager/internal/db"
	"task-manager/internal/endpoints/auth"
	"task-manager/internal/endpoints/gitlab"
	"task-manager/internal/endpoints/organizations"
	"task-manager/internal/endpoints/permissions"
	orgmembers "task-manager/internal/endpoints/organizations/members"
	orgroles "task-manager/internal/endpoints/organizations/roles"
	orgstatuses "task-manager/internal/endpoints/organizations/statuses"
	orgtags "task-manager/internal/endpoints/organizations/tags"
	"task-manager/internal/endpoints/projects"
	projmembers "task-manager/internal/endpoints/projects/members"
	projroles "task-manager/internal/endpoints/projects/roles"
	projsprints "task-manager/internal/endpoints/projects/sprints"
	sprinttasks "task-manager/internal/endpoints/projects/sprints/tasks"
	"task-manager/internal/endpoints/statuses"
	"task-manager/internal/endpoints/tags"
	"task-manager/internal/endpoints/tasks"
	taskassignees "task-manager/internal/endpoints/tasks/assignees"
	tasktags "task-manager/internal/endpoints/tasks/tags"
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

	// ── Sprints ───────────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, projsprints.CreateSprintEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectManageSprints),
	)
	httplib.RegisterProtectedEndpoint(r, projsprints.ListSprintsEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectRead),
	)
	httplib.RegisterProtectedEndpoint(r, projsprints.GetSprintEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectRead),
	)
	httplib.RegisterProtectedEndpoint(r, projsprints.UpdateSprintEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectManageSprints),
	)
	httplib.RegisterProtectedEndpoint(r, projsprints.DeleteSprintEndpoint{},
		middleware.RequireAuth,
		middleware.RequireProjectPermission(db.ProjectPermissionProjectManageSprints),
	)

	// ── Sprint Tasks ──────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, sprinttasks.ListSprintTasksEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, sprinttasks.CreateSprintTaskEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, sprinttasks.UpdateSprintTaskEndpoint{},
		middleware.RequireAuth,
	)

	// ── Org Statuses ──────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, orgstatuses.CreateOrgStatusEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, orgstatuses.ListOrgStatusesEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)

	// ── User Statuses ─────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, statuses.CreateUserStatusEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, statuses.ListUserStatusesEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, statuses.GetStatusEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, statuses.UpdateStatusEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, statuses.DeleteStatusEndpoint{},
		middleware.RequireAuth,
	)

	// ── Org Tags ──────────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, orgtags.CreateOrgTagEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)
	httplib.RegisterProtectedEndpoint(r, orgtags.ListOrgTagsEndpoint{},
		middleware.RequireAuth,
		middleware.RequireOrgMembership,
	)

	// ── User Tags ─────────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, tags.CreateUserTagEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tags.ListUserTagsEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tags.GetTagEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tags.UpdateTagEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tags.DeleteTagEndpoint{},
		middleware.RequireAuth,
	)

	// ── Tasks ─────────────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, tasks.CreateTaskEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tasks.ListMyTasksEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tasks.GetTaskEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tasks.UpdateTaskEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tasks.PatchTaskStatusEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tasks.DeleteTaskEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tasks.ListSubtasksEndpoint{},
		middleware.RequireAuth,
	)

	// ── Task Assignees ────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, taskassignees.AssignTaskEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, taskassignees.ListTaskAssigneesEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, taskassignees.UnassignTaskEndpoint{},
		middleware.RequireAuth,
	)

	// ── Task Tags ─────────────────────────────────────────────────────────────────
	httplib.RegisterProtectedEndpoint(r, tasktags.AddTagToTaskEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tasktags.ListTaskTagsEndpoint{},
		middleware.RequireAuth,
	)
	httplib.RegisterProtectedEndpoint(r, tasktags.RemoveTagFromTaskEndpoint{},
		middleware.RequireAuth,
	)
}
