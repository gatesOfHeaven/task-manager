package schemas

import (
	"task-manager/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

// ── Request bodies ────────────────────────────────────────────────────────────

type InviteBody struct {
	Email  string `json:"email"  validate:"required,email"`
	RoleID string `json:"roleId" validate:"required"`
}

type AcceptInviteBody struct {
	Token string `json:"token" validate:"required"`
}

type CreateOrgBody struct {
	Name        string `json:"name"        validate:"required"`
	Description string `json:"description"`
}

type UpdateOrgBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateOrgMemberBody struct {
	UserID string `json:"userId" validate:"required,uuid"`
	RoleID string `json:"roleId" validate:"required,uuid"`
}

type UpdateOrgMemberBody struct {
	RoleID string `json:"roleId"  validate:"required,uuid"`
	Status string `json:"status"  validate:"required"`
}

type CreateOrgRoleBody struct {
	Name               string   `json:"name"                validate:"required"`
	OrgPermissions     []string `json:"orgPermissions"`
	MembersPermissions []string `json:"membersPermissions"`
	RolesPermissions   []string `json:"rolesPermissions"`
}

// ── Path params ───────────────────────────────────────────────────────────────

type OrgMemberPathParams struct {
	OrgID    string `path:"orgId"    validate:"required,uuid"`
	MemberID string `path:"memberId" validate:"required,uuid"`
}

type OrgRolePathParams struct {
	OrgID  string `path:"orgId"  validate:"required"`
	RoleID string `path:"roleId" validate:"required"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type OrgResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Name        string             `json:"name"`
	Description pgtype.Text        `json:"description"`
	Owner       pgtype.UUID        `json:"owner"`
	RoleName    string             `json:"roleName"`
	CreatedAt   pgtype.Timestamptz `json:"createdAt"`
}

type OrgUserResponse struct {
	ID    pgtype.UUID `json:"id"`
	Name  string      `json:"name"`
	Email string      `json:"email"`
}

type OrgMemberResponse struct {
	ID           pgtype.UUID        `json:"id"`
	Organization pgtype.UUID        `json:"organization"`
	User         OrgUserResponse    `json:"user"`
	RoleName     string             `json:"roleName"`
	Status       db.MemberStatus    `json:"status"`
	CreatedAt    pgtype.Timestamptz `json:"createdAt"`
}

type OrgMemberMeResponse struct {
	Role               string                    `json:"role"`
	OrgPermissions     []db.OrgPermission        `json:"orgPermissions"`
	MembersPermissions []db.OrgMembersPermission `json:"membersPermissions"`
	RolesPermissions   []db.OrgRolesPermission   `json:"rolesPermissions"`
}

type OrgRoleResponse struct {
	ID                 pgtype.UUID               `json:"id"`
	Name               string                    `json:"name"`
	OrgPermissions     []db.OrgPermission        `json:"orgPermissions"`
	MembersPermissions []db.OrgMembersPermission `json:"membersPermissions"`
	RolesPermissions   []db.OrgRolesPermission   `json:"rolesPermissions"`
	CreatedAt          pgtype.Timestamptz        `json:"createdAt"`
}
