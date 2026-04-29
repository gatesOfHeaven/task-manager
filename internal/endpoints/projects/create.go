package projects

import (
	"errors"
	"net/http"
	"strings"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"

	"github.com/jackc/pgx/v5/pgconn"
)

type CreateProjectEndpoint struct{}

func (CreateProjectEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects" }
func (CreateProjectEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateProjectEndpoint) GetSummary() string { return "Create a project" }

func (CreateProjectEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateProjectBody, pkg.None],
) httplib.Response[schemas.ProjectResponse] {
	orgMember := httplib.Resolve[db.OrganizationMember](req.Ctx)
	orgID := httplib.Resolve[db.Organization](req.Ctx).ID
	userID := orgMember.User

	code := req.Body.Code
	if code != strings.ToUpper(code) {
		return httplib.ErrUnprocessable[schemas.ProjectResponse]("Code must be uppercase letters only")
	}

	project, err := dblib.Transaction(req.Ctx, "create project", func(q *db.Queries) (db.Project, error) {
		// 1. Create project.
		project, err := q.CreateProject(req.Ctx, db.CreateProjectParams{
			Organization: orgID,
			Owner:        orgMember.ID,
			Name:         req.Body.Name,
			Description:  dblib.NullText(req.Body.Description),
			Code:         code,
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
				db.ProjectPermissionProjectReadRepositories,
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
			RepositoryPermissions: []db.RepositoryPermission{
				db.RepositoryPermissionRepositoryRead,
				db.RepositoryPermissionRepositoryUpdate,
				db.RepositoryPermissionRepositoryDelete,
				db.RepositoryPermissionRepositoryRotateSecret,
			},
			PrPermissions: []db.PrPermission{
				db.PrPermissionPrEdit,
				db.PrPermissionPrFinish,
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

		return project, nil
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return httplib.ErrConflict[schemas.ProjectResponse]("A project with this code already exists in this organization")
		}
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
			Code:         project.Code,
			CreatedAt:    project.CreatedAt,
		},
	}
}
