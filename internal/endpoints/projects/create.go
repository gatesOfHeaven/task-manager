package projects

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type CreateProjectEndpoint struct{}

func (CreateProjectEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects" }
func (CreateProjectEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateProjectEndpoint) GetSummary() string { return "Create a project" }

func (CreateProjectEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateProjectBody, pkg.None],
) httplib.Response[schemas.ProjectResponse] {
	me := httplib.Resolve[dtos.UserDTO](req.Ctx)
	orgID := httplib.Resolve[db.Organization](req.Ctx).ID
	userID, err := dblib.ParseUUID(me.ID)
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectResponse](err)
	}

	project, err := dblib.Transaction(req.Ctx, "create project", func(q *db.Queries) (db.Project, error) {
		// 1. Create project.
		project, err := q.CreateProject(req.Ctx, db.CreateProjectParams{
			Organization: orgID,
			Owner:        userID,
			Name:         req.Body.Name,
			Description:  dblib.NullText(req.Body.Description),
		})
		if err != nil {
			return project, err
		}

		// 2. Create default admin role with all project permissions.
		adminRole, err := q.CreateProjectRole(req.Ctx, db.CreateProjectRoleParams{
			Project: project.ID,
			Name:    "admin",
			Permissions: []db.ProjectPermission{
				db.ProjectPermissionProjectCreate,
				db.ProjectPermissionProjectRead,
				db.ProjectPermissionProjectUpdate,
				db.ProjectPermissionProjectDelete,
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
			return project, err
		}

		// 3. Add the creator as a project member with the admin role.
		if _, err = q.CreateProjectMember(req.Ctx, db.CreateProjectMemberParams{
			Project: project.ID,
			User:    userID,
			Role:    adminRole.ID,
			Status:  db.MemberStatusActive,
		}); err != nil {
			return project, err
		}

		// 4. Add all org admins (members whose role has all org permissions) as project admins,
		orgAdmins, err := q.ListOrganizationAdminMembers(req.Ctx, orgID)
		if err != nil && !dblib.NoRowsErr(err) {
			return project, err
		}

		// skipping the creator who was already added.
		for _, admin := range orgAdmins {
			if admin.User == userID {
				continue // already added as creator
			}
			if _, err = q.CreateProjectMember(req.Ctx, db.CreateProjectMemberParams{
				Project: project.ID,
				User:    admin.User,
				Role:    adminRole.ID,
				Status:  db.MemberStatusActive,
			}); err != nil {
				return project, err
			}
		}
		return project, nil
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("Error to create project")
		return httplib.ErrInternal[schemas.ProjectResponse](err)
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
