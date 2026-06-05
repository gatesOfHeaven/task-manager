package endpoints

import (
	"task-manager/internal/db"
	"task-manager/internal/endpoints/auth"
	"task-manager/internal/endpoints/gitlab"
	"task-manager/internal/endpoints/organizations"
	organalytics "task-manager/internal/endpoints/organizations/analytics"
	orgmembers "task-manager/internal/endpoints/organizations/members"
	orgroles "task-manager/internal/endpoints/organizations/roles"
	"task-manager/internal/endpoints/permissions"
	"task-manager/internal/endpoints/projects"
	projanalytics "task-manager/internal/endpoints/projects/analytics"
	projdocdirs "task-manager/internal/endpoints/projects/docs/directories"
	projdocfiles "task-manager/internal/endpoints/projects/docs/files"
	projdocsnapshots "task-manager/internal/endpoints/projects/docs/files/snapshots"
	projmembers "task-manager/internal/endpoints/projects/members"
	projprs "task-manager/internal/endpoints/projects/pull_requests"
	projrepos "task-manager/internal/endpoints/projects/repositories"
	repomrs "task-manager/internal/endpoints/projects/repositories/merge_requests"
	projroles "task-manager/internal/endpoints/projects/roles"
	"task-manager/internal/endpoints/projects/sprints"
	sprinttasks "task-manager/internal/endpoints/projects/sprints/tasks"
	sprinttaskattachments "task-manager/internal/endpoints/projects/sprints/tasks/attachments"
	"task-manager/internal/endpoints/projects/sprints/tasks/events"
	sprinttaskprs "task-manager/internal/endpoints/projects/sprints/tasks/pull_requests"
	sprinttaskprreviews "task-manager/internal/endpoints/projects/sprints/tasks/pull_requests/reviews"
	"task-manager/internal/endpoints/statuses"
	"task-manager/internal/endpoints/tags"
	"task-manager/internal/endpoints/users"
	usertasks "task-manager/internal/endpoints/users/tasks"
	usertaskattachments "task-manager/internal/endpoints/users/tasks/attachments"
	"task-manager/internal/middlewares"
	"task-manager/pkg/httplib"
	"time"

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

	// ── GitLab OAuth ──────────────────────────────────────────────────────────
	set(r, gitlab.ConnectGitLabEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, gitlab.ListGitLabProjectsEndpoint{}, middlewares.AuthInDBMiddleware)

	// ── Organizations ─────────────────────────────────────────────────────────
	set(r, organizations.ListOrgsEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, organizations.CreateOrgEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, organizations.GetOrgEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
	set(r, organizations.GetOrgMeEndpoint{}, middlewares.OrganizationMembershipMiddleware())
	set(r, organizations.UpdateOrgEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, organizations.DeleteOrgEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgDelete))

	// ── Organization Invites ──────────────────────────────────────────────────
	set(r, organizations.SendInviteEndpoint{}, middlewares.OrganizationMemberInvitationPermissionMiddleware(db.OrgMembersPermissionMembersInvite))
	set(r, organizations.AcceptInviteEndpoint{}, middlewares.AuthInDBMiddleware)

	// ── Organization Members ──────────────────────────────────────────────────
	set(r, orgmembers.CreateMemberEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, orgmembers.ListMembersEndpoint{}, middlewares.OrganizationMemberInvitationPermissionMiddleware(db.OrgMembersPermissionMembersRead))
	set(r, orgmembers.UpdateMemberEndpoint{}, middlewares.OrganizationMemberPermissionMiddleware(db.OrgMembersPermissionMembersUpdate))
	set(r, orgmembers.DeleteMemberEndpoint{}, middlewares.OrganizationMemberPermissionMiddleware(db.OrgMembersPermissionMembersDelete))

	// ── Organization Roles ────────────────────────────────────────────────────
	set(r, orgroles.ListRolesEndpoint{}, middlewares.OrganizationRolesReadPermissionMiddleware())
	set(r, orgroles.CreateRoleEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, orgroles.UpdateRoleEndpoint{}, middlewares.OrganizationRolePermissionMiddleware(db.OrgRolesPermissionRolesUpdate))
	set(r, orgroles.DeleteRoleEndpoint{}, middlewares.OrganizationRolePermissionMiddleware(db.OrgRolesPermissionRolesDelete))

	// ── Projects ──────────────────────────────────────────────────────────────
	set(r, projects.CreateProjectEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, projects.ListProjectsEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
	set(r, projects.GetProjectEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead))
	set(r, projects.GetProjectMeEndpoint{}, middlewares.ProjectMembershipMiddleware())
	set(r, projects.UpdateProjectEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectUpdate))
	set(r, projects.DeleteProjectEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectDelete))

	// ── Project Repositories ──────────────────────────────────────────────────
	set(r, projrepos.CreateRepositoryEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageRepositories))
	set(r, projrepos.ListRepositoriesEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectReadRepositories))
	set(r, projrepos.GetRepositoryEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryRead))
	set(r, projrepos.UpdateRepositoryEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryUpdate))
	set(r, projrepos.DeleteRepositoryEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryDelete))
	set(r, projrepos.SyncRepositoryEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryUpdate), middlewares.RateLimiterMiddleware(1, time.Minute))
	set(r, repomrs.ListMergeRequestsEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryRead))
	set(r, repomrs.GetMergeRequestEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryRead))
	set(r, repomrs.EditMergeRequestEndpoint{}, middlewares.PullRequestPermissionMiddleware(db.PrPermissionPrEdit))
	set(r, repomrs.FinishMergeRequestEndpoint{}, middlewares.PullRequestPermissionMiddleware(db.PrPermissionPrFinish))
	set(r, repomrs.GetMergeRequestDiffEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryRead))
	set(r, repomrs.GetMergeRequestCommitsEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryRead))

	// ── Project Pull Requests ─────────────────────────────────────────────────
	set(r, projprs.TriggerAIReviewEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead), middlewares.RateLimiterMiddleware(1, time.Hour), middlewares.OrgTokenLimitMiddleware())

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

	// ── Sprints ───────────────────────────────────────────────────────────────
	set(r, sprints.CreateSprintEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageSprints))
	set(r, sprints.ListSprintsEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead))
	set(r, sprints.GetSprintEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectRead))
	set(r, sprints.UpdateSprintEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageSprints))
	set(r, sprints.DeleteSprintEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectManageSprints))

	// ── Sprint Tasks ──────────────────────────────────────────────────────────
	set(r, sprinttasks.CreateSprintTaskEndpoint{}, middlewares.ProjectSprintTaskPermissionMiddleware(db.TaskPermissionTaskCreate))
	set(r, sprinttasks.ListSprintTasksEndpoint{}, middlewares.ProjectSprintTaskPermissionMiddleware(db.TaskPermissionTaskRead))
	set(r, sprinttasks.GetSprintTaskEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))
	set(r, sprinttasks.UpdateSprintTaskEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskUpdate))
	set(r, sprinttasks.UpdateSprintTaskStatusEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))

	// ── Sprint Task Events ───────────────────────────────────────────────────
	set(r, events.CreateSprintTaskEventEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))
	set(r, events.ListSprintTaskEventsEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))

	// ── Sprint Task Pull Requests ─────────────────────────────────────────────
	set(r, sprinttaskprs.CreateTaskPullRequestEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))
	set(r, sprinttaskprs.ListTaskPullRequestsEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))

	// ── Sprint Task Pull Request Reviews ──────────────────────────────────────
	set(r, sprinttaskprreviews.CreatePullRequestReviewCommentEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))
	set(r, sprinttaskprreviews.DeletePullRequestReviewCommentEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))
	set(r, sprinttaskprreviews.PublishPullRequestReviewEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))
	set(r, sprinttaskprreviews.ListPullRequestReviewsEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))

	// ── Sprint Task Attachments ────────────────────────────────────────────────
	set(r, sprinttaskattachments.PresignSprintTaskAttachmentEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskUpdate))
	set(r, sprinttaskattachments.ConfirmSprintTaskAttachmentEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskUpdate))
	set(r, sprinttaskattachments.ListSprintTaskAttachmentsEndpoint{}, middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead))

	// ── Org Tags ──────────────────────────────────────────────────────────────────
	set(r, tags.OrgListTagsEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
	set(r, tags.OrgCreateTagEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, tags.OrgUpdateTagEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, tags.OrgDeleteTagEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))

	// ── User Tags ─────────────────────────────────────────────────────────────────
	set(r, tags.UserListTagsEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, tags.UserCreateTagEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, tags.UserUpdateTagEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, tags.UserDeleteTagEndpoint{}, middlewares.AuthInDBMiddleware)

	// ── System Statuses ───────────────────────────────────────────────────────────
	set(r, statuses.SystemListStatusesEndpoint{})

	// ── Org Statuses ──────────────────────────────────────────────────────────────
	set(r, statuses.OrgListStatusesEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
	set(r, statuses.OrgCreateStatusEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, statuses.OrgUpdateStatusEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, statuses.OrgDeleteStatusEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate))
	set(r, statuses.OrgReorderStatusesEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgManageStatus))

	// ── User Statuses ─────────────────────────────────────────────────────────────
	set(r, statuses.UserListStatusesEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, statuses.UserCreateStatusEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, statuses.UserUpdateStatusEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, statuses.UserDeleteStatusEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, statuses.UserReorderStatusesEndpoint{}, middlewares.AuthInDBMiddleware)

	// ── Personal Tasks ────────────────────────────────────────────────────────────
	set(r, usertasks.ListPersonalTasksEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, usertasks.CreatePersonalTaskEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, usertasks.GetPersonalTaskEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, usertasks.UpdatePersonalTaskEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, usertasks.DeletePersonalTaskEndpoint{}, middlewares.AuthInDBMiddleware)

	// ── Personal Task Attachments ─────────────────────────────────────────────────
	set(r, usertaskattachments.PresignPersonalTaskAttachmentEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, usertaskattachments.ConfirmPersonalTaskAttachmentEndpoint{}, middlewares.AuthInDBMiddleware)
	set(r, usertaskattachments.ListPersonalTaskAttachmentsEndpoint{}, middlewares.AuthInDBMiddleware)

	// ── Project Documentation ─────────────────────────────────────────────────────
	set(r, projdocdirs.CreateDirectoryEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionDocWrite))
	set(r, projdocdirs.GetRootDirectoryEndpoint{}, middlewares.ProjectMembershipMiddleware())
	set(r, projdocdirs.GetDirectoryEndpoint{}, middlewares.DocDirectoryMiddleware())
	set(r, projdocdirs.GetDirectoryTreeEndpoint{}, middlewares.DocDirectoryMiddleware())
	set(r, projdocdirs.UpdateDirectoryEndpoint{}, middlewares.DocDirectoryPermissionMiddleware(db.ProjectPermissionDocWrite))
	set(r, projdocdirs.DeleteDirectoryEndpoint{}, middlewares.DocDirectoryPermissionMiddleware(db.ProjectPermissionDocWrite))
	set(r, projdocfiles.CreateFileEndpoint{}, middlewares.DocDirectoryPermissionMiddleware(db.ProjectPermissionDocWrite))
	set(r, projdocfiles.ListFilesEndpoint{}, middlewares.DocDirectoryMiddleware())
	set(r, projdocfiles.GetFileEndpoint{}, middlewares.DocFileMiddleware())
	set(r, projdocfiles.UpdateFileEndpoint{}, middlewares.DocFilePermissionMiddleware(db.ProjectPermissionDocWrite))
	set(r, projdocfiles.DeleteFileEndpoint{}, middlewares.DocFilePermissionMiddleware(db.ProjectPermissionDocWrite))
	set(r, projdocsnapshots.ListSnapshotsEndpoint{}, middlewares.DocFileMiddleware())
	set(r, projdocsnapshots.GetSnapshotEndpoint{}, middlewares.DocFileMiddleware())
	set(r, projdocsnapshots.RestoreSnapshotEndpoint{}, middlewares.DocFilePermissionMiddleware(db.ProjectPermissionDocWrite))

	// ── Org Analytics ─────────────────────────────────────────────────────────────
	set(r, organalytics.OrgOverviewEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgStatistics))
	set(r, organalytics.OrgProjectsSummaryEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgStatistics))
	set(r, organalytics.OrgMembersActivityEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgStatistics))

	// ── Project Analytics ─────────────────────────────────────────────────────────
	set(r, projanalytics.ProjectOverviewEndpoint{}, middlewares.AnalyticsProjectPermissionMiddleware)
	set(r, projanalytics.ProjectSprintsEndpoint{}, middlewares.AnalyticsProjectPermissionMiddleware)
	set(r, projanalytics.ProjectTaskTimeSeriesEndpoint{}, middlewares.AnalyticsProjectPermissionMiddleware)
	set(r, projanalytics.ProjectTeamActivityEndpoint{}, middlewares.AnalyticsProjectPermissionMiddleware)
}

func set[P, Q, B, H, R any](r *router.Router, endpoint httplib.Endpoint[P, Q, B, H, R], mws ...httplib.Middleware) {
	httplib.RegisterEndpoint(r, endpoint, middlewares.WithDefaultMiddlewares(mws))
}
