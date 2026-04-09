package schemas

import (
	"task-manager/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

// ── Request bodies ────────────────────────────────────────────────────────────

type InviteBody struct {
	Email  string `json:"email"   validate:"required,email"`
	RoleID string `json:"role_id" validate:"required"`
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
	UserID string `json:"user_id" validate:"required"`
	RoleID string `json:"role_id" validate:"required"`
}

type UpdateOrgMemberBody struct {
	RoleID string `json:"role_id"`
	Status string `json:"status"`
}

type CreateOrgRoleBody struct {
	Name               string   `json:"name"                validate:"required"`
	OrgPermissions     []string `json:"org_permissions"`
	MembersPermissions []string `json:"members_permissions"`
	RolesPermissions   []string `json:"roles_permissions"`
}

// ── Path params ───────────────────────────────────────────────────────────────

type OrgPathParams struct {
	OrgID string `path:"orgId" validate:"required"`
}

type OrgMemberPathParams struct {
	OrgID    string `path:"orgId"    validate:"required"`
	MemberID string `path:"memberId" validate:"required"`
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
	RoleName    string             `json:"role_name"`
	CreatedAt   pgtype.Timestamptz `json:"created_at"`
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
	RoleName     string             `json:"role_name"`
	Status       db.MemberStatus    `json:"status"`
	CreatedAt    pgtype.Timestamptz `json:"created_at"`
}

type OrgMemberMeResponse struct {
	Role               string                     `json:"role"`
	OrgPermissions     []db.OrgPermission         `json:"org_permissions"`
	MembersPermissions []db.OrgMembersPermission  `json:"members_permissions"`
	RolesPermissions   []db.OrgRolesPermission    `json:"roles_permissions"`
}

type OrgRoleResponse struct {
	ID                 pgtype.UUID                `json:"id"`
	Name               string                     `json:"name"`
	OrgPermissions     []db.OrgPermission         `json:"org_permissions"`
	MembersPermissions []db.OrgMembersPermission  `json:"members_permissions"`
	RolesPermissions   []db.OrgRolesPermission    `json:"roles_permissions"`
	CreatedAt          pgtype.Timestamptz         `json:"created_at"`
}
