package schemas

import (
	"task-manager/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

// ── Request bodies ────────────────────────────────────────────────────────────

type CreateProjectBody struct {
	Name        string `json:"name"        validate:"required"`
	Description string `json:"description"`
}

type UpdateProjectBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateProjectMemberBody struct {
	UserID string `json:"userId" validate:"required,uuid"`
	RoleID string `json:"roleId" validate:"required,uuid"`
}

type UpdateProjectMemberBody struct {
	RoleID string `json:"roleId" validate:"required,uuid"`
	Status string `json:"status"  validate:"required"`
}

type CreateProjectRoleBody struct {
	Name        string   `json:"name"        validate:"required"`
	Permissions []string `json:"permissions" validate:"required,min=1"`
}

// ── Path params ───────────────────────────────────────────────────────────────

type ProjectPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
}

type ProjectMemberPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	MemberID  string `path:"memberId"  validate:"required,uuid"`
}

type ProjectRolePathParams struct {
	OrgID     string `path:"orgId"     validate:"required"`
	ProjectID string `path:"projectId" validate:"required"`
	RoleID    string `path:"roleId"    validate:"required"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type ProjectResponse struct {
	ID           pgtype.UUID        `json:"id"`
	Name         string             `json:"name"`
	Description  pgtype.Text        `json:"description"`
	Organization pgtype.UUID        `json:"organization"`
	Owner        pgtype.UUID        `json:"owner"`
	CreatedAt    pgtype.Timestamptz `json:"createdAt"`
}

type ProjectMemberResponse struct {
	ID        pgtype.UUID        `json:"id"`
	Project   pgtype.UUID        `json:"project"`
	User      pgtype.UUID        `json:"user"`
	Role      pgtype.UUID        `json:"role"`
	Status    db.MemberStatus    `json:"status"`
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
}

type ProjectRoleResponse struct {
	ID          pgtype.UUID           `json:"id"`
	Project     pgtype.UUID           `json:"project"`
	Name        string                `json:"name"`
	Permissions []db.ProjectPermission `json:"permissions"`
	CreatedAt   pgtype.Timestamptz    `json:"createdAt"`
}
