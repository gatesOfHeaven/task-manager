package organizations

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

type CreateOrgEndpoint struct{}

func (CreateOrgEndpoint) GetPath() string    { return "/api/v1/organizations" }
func (CreateOrgEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateOrgEndpoint) GetSummary() string { return "Create an organization" }

func (CreateOrgEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateOrgBody, pkg.None],
) httplib.Response[schemas.OrgResponse] {
	me := httplib.Resolve[dtos.UserDTO](req.Ctx)

	ownerID, err := dblib.ParseUUID(me.ID)
	if err != nil {
		return httplib.ErrInternal[schemas.OrgResponse](err)
	}

	org, err := dblib.Transaction(req.Ctx, "create org", func(q *db.Queries) (db.Organization, error) {
		// 1. Create organization.
		org, err := q.CreateOrganization(req.Ctx, db.CreateOrganizationParams{
			Owner:       ownerID,
			Name:        req.Body.Name,
			Description: dblib.NullText(req.Body.Description),
		})
		if err != nil {
			return org, err
		}

		// 2. Create default admin role with all permissions across all domains.
		adminRole, err := q.CreateOrganizationRole(req.Ctx, db.CreateOrganizationRoleParams{
			Organization: org.ID,
			Name:         "admin",
			OrgPermissions: []db.OrgPermission{
				db.OrgPermissionOrgRead,
				db.OrgPermissionOrgUpdate,
				db.OrgPermissionOrgDelete,
				db.OrgPermissionOrgStatistics,
				db.OrgPermissionOrgManageIntegrations,
				db.OrgPermissionOrgManageStatus,
				db.OrgPermissionOrgManageTags,
			},
			MembersPermissions: []db.OrgMembersPermission{
				db.OrgMembersPermissionMembersRead,
				db.OrgMembersPermissionMembersInvite,
				db.OrgMembersPermissionMembersUpdate,
				db.OrgMembersPermissionMembersDelete,
				db.OrgMembersPermissionMembersManageStatus,
			},
			RolesPermissions: []db.OrgRolesPermission{
				db.OrgRolesPermissionRolesRead,
				db.OrgRolesPermissionRolesCreate,
				db.OrgRolesPermissionRolesUpdate,
				db.OrgRolesPermissionRolesDelete,
				db.OrgRolesPermissionRolesAssign,
			},
		})
		if err != nil {
			return org, err
		}

		// 3. Add creator as a member with the admin role.
		if _, err = q.CreateOrganizationMember(req.Ctx, db.CreateOrganizationMemberParams{
			Organization: org.ID,
			User:         ownerID,
			Role:         adminRole.ID,
			Status:       db.MemberStatusActive,
		}); err != nil {
			return org, err
		}

		// 4. Seed system status preferences for the new org.
		if err = q.SeedOrgSystemPreferences(req.Ctx, org.ID); err != nil {
			return org, err
		}
		return org, nil
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("Error to create organization")
		return httplib.ErrInternal[schemas.OrgResponse](err)
	}

	return httplib.Response[schemas.OrgResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Organization created"},
		Data: schemas.OrgResponse{
			ID:          org.ID,
			Name:        org.Name,
			Description: org.Description,
			Owner:       org.Owner,
			CreatedAt:   org.CreatedAt,
		},
	}
}
