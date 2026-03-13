package schemas

import (
	"task-manager/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

// ── Request bodies ────────────────────────────────────────────────────────────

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
	Name        string   `json:"name"        validate:"required"`
	Permissions []string `json:"permissions" validate:"required,min=1"`
}

// ── Path params ───────────────────────────────────────────────────────────────

type OrgPathParams struct {
	OrgID string `path:"orgId" validate:"required"`
}

type OrgMemberPathParams struct {
	OrgID    string `path:"orgId"    validate:"required"`
	MemberID string `path:"memberId" validate:"required"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type OrgResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Name        string             `json:"name"`
	Description pgtype.Text        `json:"description"`
	Owner       pgtype.UUID        `json:"owner"`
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
	Role         pgtype.UUID        `json:"role"`
	Status       db.MemberStatus    `json:"status"`
	CreatedAt    pgtype.Timestamptz `json:"created_at"`
}

type OrgRoleResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Name        string             `json:"name"`
	Permissions []db.OrgPermission `json:"permissions"`
	CreatedAt   pgtype.Timestamptz `json:"created_at"`
}
