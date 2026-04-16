package projects

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type CreateProjectEndpoint struct{}

func (CreateProjectEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects" }
func (CreateProjectEndpoint) GetMethod() string  { return "POST" }
func (CreateProjectEndpoint) GetSummary() string { return "Create a project" }

func (CreateProjectEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, schemas.CreateProjectBody, pkg.None],
) httplib.Response[schemas.ProjectResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}
	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	tx, err := dblib.DbCtx.Begin(ctx)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create project: begin tx")
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	defer tx.Rollback(ctx)

	q := db.New(tx)

	// Resolve the caller's org member record (project.owner references org_members.id).
	callerMember, err := q.GetOrganizationMember(ctx, db.GetOrganizationMemberParams{Organization: orgID, User: userID})
	if err != nil {
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Not an organization member"}}
	}

	// 1. Create project.
	project, err := q.CreateProject(ctx, db.CreateProjectParams{
		Organization: orgID,
		Owner:        callerMember.ID,
		Name:         req.Body.Name,
		Description:  conv.NullText(req.Body.Description),
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create project: CreateProject")
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// 2. Create default admin role with all project permissions.
	adminRole, err := q.CreateProjectRole(ctx, db.CreateProjectRoleParams{
		Project: project.ID,
		Name:    "admin",
		Permissions: []db.ProjectPermission{
			db.ProjectPermissionProjectCreate,
			db.ProjectPermissionProjectRead,
			db.ProjectPermissionProjectUpdate,
			db.ProjectPermissionProjectDelete,
			db.ProjectPermissionProjectManageMembers,
			db.ProjectPermissionProjectManagePlugins,
			db.ProjectPermissionProjectManageRepositories,
			db.ProjectPermissionProjectManageRoles,
			db.ProjectPermissionProjectManageSprints,
		},
		TaskPermissions: []db.TaskPermission{
			db.TaskPermissionTaskAssign,
			db.TaskPermissionTaskCreate,
			db.TaskPermissionTaskRead,
			db.TaskPermissionTaskUpdate,
			db.TaskPermissionTaskDelete,
			db.TaskPermissionTaskManageTags,
		},
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create project: CreateProjectRole")
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: err.Error()}}
	}

	// 3. Add the creator as a project member with the admin role.
	if _, err = q.CreateProjectMember(ctx, db.CreateProjectMemberParams{
		Project: project.ID,
		User:    userID,
		Role:    adminRole.ID,
		Status:  db.MemberStatusActive,
	}); err != nil {
		loglib.Logger.Error().Err(err).Msg("create project: CreateProjectMember (creator)")
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// 4. Add all org admins (members whose role has all org permissions) as project admins,
	//    skipping the creator who was already added.
	orgAdmins, err := q.ListOrganizationAdminMembers(ctx, orgID)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create project: ListOrganizationAdminMembers")
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	for _, admin := range orgAdmins {
		if admin.User == userID {
			continue // already added as creator
		}
		if _, err = q.CreateProjectMember(ctx, db.CreateProjectMemberParams{
			Project: project.ID,
			User:    admin.User,
			Role:    adminRole.ID,
			Status:  db.MemberStatusActive,
		}); err != nil {
			loglib.Logger.Error().Err(err).Str("user", conv.UUIDToString(admin.User)).Msg("create project: CreateProjectMember (org admin)")
			return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
	}

	if err = tx.Commit(ctx); err != nil {
		loglib.Logger.Error().Err(err).Msg("create project: commit tx")
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.ProjectResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Project created"},
		Data: schemas.ProjectResponse{
			ID:           project.ID,
			Name:         project.Name,
			Description:  project.Description,
			Organization: project.Organization,
			CreatedAt:    project.CreatedAt,
		},
	}
}
