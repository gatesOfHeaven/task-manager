package organizations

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

type CreateOrgEndpoint struct{}

func (CreateOrgEndpoint) GetPath() string    { return "/api/v1/organizations" }
func (CreateOrgEndpoint) GetMethod() string  { return "POST" }
func (CreateOrgEndpoint) GetSummary() string { return "Create an organization" }

func (CreateOrgEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateOrgBody, pkg.None],
) httplib.Response[schemas.OrgResponse] {
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)
	ctx := context.Background()

	ownerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	tx, err := dblib.DbCtx.Begin(ctx)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create org: begin tx")
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	defer tx.Rollback(ctx)

	q := db.New(tx)

	// 1. Create organization.
	org, err := q.CreateOrganization(ctx, db.CreateOrganizationParams{
		Owner:       ownerID,
		Name:        req.Body.Name,
		Description: conv.NullText(req.Body.Description),
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create org: CreateOrganization")
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// 2. Create default admin role with all permissions across all domains.
	adminRole, err := q.CreateOrganizationRole(ctx, db.CreateOrganizationRoleParams{
		Organization: org.ID,
		Name:         "admin",
		OrgPermissions: []db.OrgPermission{
			db.OrgPermissionOrgRead,
			db.OrgPermissionOrgUpdate,
			db.OrgPermissionOrgDelete,
			db.OrgPermissionOrgStatistics,
		},
		MembersPermissions: []db.OrgMembersPermission{
			db.OrgMembersPermissionMembersInvite,
			db.OrgMembersPermissionMembersUpdate,
			db.OrgMembersPermissionMembersDelete,
		},
		RolesPermissions: []db.OrgRolesPermission{
			db.OrgRolesPermissionRolesCreate,
			db.OrgRolesPermissionRolesUpdate,
			db.OrgRolesPermissionRolesDelete,
		},
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create org: CreateOrganizationRole")
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// 3. Add creator as a member with the admin role.
	if _, err = q.CreateOrganizationMember(ctx, db.CreateOrganizationMemberParams{
		Organization: org.ID,
		User:         ownerID,
		Role:         adminRole.ID,
		Status:       db.MemberStatusActive,
	}); err != nil {
		loglib.Logger.Error().Err(err).Msg("create org: CreateOrganizationMember")
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// 4. Seed 3 default org-scoped statuses.
	for _, name := range []string{"Backlog", "In Progress", "Done"} {
		if _, err := q.CreateStatus(ctx, db.CreateStatusParams{
			CreatedBy:    ownerID,
			Organization: org.ID,
			Name:         name,
		}); err != nil {
			loglib.Logger.Error().Err(err).Str("status", name).Msg("create org: seed status")
			return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
	}

	if err = tx.Commit(ctx); err != nil {
		loglib.Logger.Error().Err(err).Msg("create org: commit tx")
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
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
