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
	UserID string `json:"user_id" validate:"required"`
	RoleID string `json:"role_id" validate:"required"`
}

type UpdateProjectMemberBody struct {
	RoleID string `json:"role_id"`
	Status string `json:"status"`
}

type CreateProjectRoleBody struct {
	Name            string   `json:"name"             validate:"required"`
	Permissions     []string `json:"permissions"      validate:"required,min=1"`
	TaskPermissions []string `json:"task_permissions"`
}

type UpdateProjectRoleBody struct {
	Name            string   `json:"name"`
	Permissions     []string `json:"permissions"`
	TaskPermissions []string `json:"task_permissions"`
}

// ── Path params ───────────────────────────────────────────────────────────────

type ProjectPathParams struct {
	OrgID     string `path:"orgId"     validate:"required"`
	ProjectID string `path:"projectId" validate:"required"`
}

type ProjectMemberPathParams struct {
	OrgID     string `path:"orgId"     validate:"required"`
	ProjectID string `path:"projectId" validate:"required"`
	MemberID  string `path:"memberId"  validate:"required"`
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
	CreatedAt    pgtype.Timestamptz `json:"created_at"`
}

type ProjectMemberResponse struct {
	ID        pgtype.UUID        `json:"id"`
	Project   pgtype.UUID        `json:"project"`
	User      pgtype.UUID        `json:"user"`
	Role      pgtype.UUID        `json:"role"`
	Status    db.MemberStatus    `json:"status"`
	CreatedAt pgtype.Timestamptz `json:"created_at"`
}

type ProjectRoleResponse struct {
	ID          pgtype.UUID           `json:"id"`
	Project     pgtype.UUID           `json:"project"`
	Name        string                `json:"name"`
	Permissions []db.ProjectPermission `json:"permissions"`
	TaskPermissions []db.TaskPermission  `json:"task_permissions"`
	CreatedAt   pgtype.Timestamptz    `json:"created_at"`
}

type ProjectMemberUserInfo struct {
	ID    pgtype.UUID `json:"id"`
	Name  string      `json:"name"`
	Email string      `json:"email"`
}

type ProjectMemberRoleInfo struct {
	ID              pgtype.UUID            `json:"id"`
	Name            string                 `json:"name"`
	Permissions     []db.ProjectPermission `json:"permissions"`
	TaskPermissions []db.TaskPermission    `json:"task_permissions"`
}

type ProjectMemberDetailResponse struct {
	ID        pgtype.UUID            `json:"id"`
	Project   pgtype.UUID            `json:"project"`
	User      ProjectMemberUserInfo  `json:"user"`
	Role      ProjectMemberRoleInfo  `json:"role"`
	Status    db.MemberStatus        `json:"status"`
	CreatedAt pgtype.Timestamptz     `json:"created_at"`
}

type ProjectMemberMeResponse struct {
	Role            string                 `json:"role"`
	Permissions     []db.ProjectPermission `json:"permissions"`
	TaskPermissions []db.TaskPermission    `json:"task_permissions"`
}
