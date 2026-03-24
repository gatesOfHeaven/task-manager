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
	UserID string `json:"userId" validate:"required,uuid"`
	RoleID string `json:"roleId" validate:"required,uuid"`
}

type UpdateOrgMemberBody struct {
	RoleID string `json:"roleId" validate:"required,uuid"`
	Status string `json:"status"  validate:"required"`
}

type CreateOrgRoleBody struct {
	Name        string   `json:"name"        validate:"required"`
	Permissions []string `json:"permissions" validate:"required,min=1"`
}

// ── Path params ───────────────────────────────────────────────────────────────

type OrgMemberPathParams struct {
	OrgID    string `path:"orgId"    validate:"required,uuid"`
	MemberID string `path:"memberId" validate:"required,uuid"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type OrgResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Name        string             `json:"name"`
	Description pgtype.Text        `json:"description"`
	Owner       pgtype.UUID        `json:"owner"`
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
	Role         pgtype.UUID        `json:"role"`
	Status       db.MemberStatus    `json:"status"`
	CreatedAt    pgtype.Timestamptz `json:"createdAt"`
}

type OrgRoleResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Name        string             `json:"name"`
	Permissions []db.OrgPermission `json:"permissions"`
	CreatedAt   pgtype.Timestamptz `json:"createdAt"`
}
