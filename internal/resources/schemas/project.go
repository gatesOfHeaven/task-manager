package schemas

import (
	"task-manager/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

// ── Request bodies ────────────────────────────────────────────────────────────

type CreateProjectBody struct {
	Name        string `json:"name"        validate:"required"`
	Description string `json:"description"`
	Code        string `json:"code"        validate:"required,min=2,max=10,alpha"`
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
	Name                  string   `json:"name"                   validate:"required"`
	Permissions           []string `json:"permissions"            validate:"required,min=1"`
	TaskPermissions       []string `json:"taskPermissions"`
	RepositoryPermissions []string `json:"repositoryPermissions"`
	PrPermissions         []string `json:"prPermissions"`
}

type UpdateProjectRoleBody struct {
	Name                  string   `json:"name"`
	Permissions           []string `json:"permissions"`
	TaskPermissions       []string `json:"taskPermissions"`
	RepositoryPermissions []string `json:"repositoryPermissions"`
	PrPermissions         []string `json:"prPermissions"`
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

type RepositoryPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	RepoID    string `path:"repoId"    validate:"required,uuid"`
}

// ── Repository request bodies ───────────────────────────────────────────────

type CreateRepositoryBody struct {
	AuthType        string `json:"authType"        validate:"required,oneof=oauth pat"`
	GitHostType     string `json:"gitHostType"     validate:"required,oneof=gitlab github"`
	GitLabProjectID int32  `json:"gitlabProjectId" validate:"omitempty"`
	GitHostURL      string `json:"gitHostUrl"      validate:"omitempty,url"`
	SecretKey       string `json:"secretKey"       validate:"omitempty"`
	ExpirationDate  string `json:"expirationDate"  validate:"omitempty"`
}

type UpdateRepositoryBody struct {
	Name           string `json:"name"`
	SecretKey      string `json:"secretKey"`
	ExpirationDate string `json:"expirationDate"`
}

type ListRepositoriesQuery struct {
	Actives string `query:"actives" validate:"omitempty,oneof=true false"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type ProjectResponse struct {
	ID           pgtype.UUID        `json:"id"`
	Name         string             `json:"name"`
	Description  pgtype.Text        `json:"description"`
	Organization pgtype.UUID        `json:"organization"`
	Owner        pgtype.UUID        `json:"owner"`
	Code         string             `json:"code"`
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
	ID                    pgtype.UUID               `json:"id"`
	Project               pgtype.UUID               `json:"project"`
	Name                  string                    `json:"name"`
	Permissions           []db.ProjectPermission    `json:"permissions"`
	TaskPermissions       []db.TaskPermission       `json:"taskPermissions"`
	RepositoryPermissions []db.RepositoryPermission `json:"repositoryPermissions"`
	PrPermissions         []db.PrPermission         `json:"prPermissions"`
	CreatedAt             pgtype.Timestamptz        `json:"createdAt"`
}

type ProjectMemberUserInfo struct {
	ID    pgtype.UUID `json:"id"`
	Name  string      `json:"name"`
	Email string      `json:"email"`
}

type ProjectMemberRoleInfo struct {
	ID                    pgtype.UUID               `json:"id"`
	Name                  string                    `json:"name"`
	Permissions           []db.ProjectPermission    `json:"permissions"`
	TaskPermissions       []db.TaskPermission       `json:"taskPermissions"`
	RepositoryPermissions []db.RepositoryPermission `json:"repositoryPermissions"`
	PrPermissions         []db.PrPermission         `json:"prPermissions"`
}

type ProjectMemberDetailResponse struct {
	ID        pgtype.UUID           `json:"id"`
	Project   pgtype.UUID           `json:"project"`
	User      ProjectMemberUserInfo `json:"user"`
	Role      ProjectMemberRoleInfo `json:"role"`
	Status    db.MemberStatus       `json:"status"`
	CreatedAt pgtype.Timestamptz    `json:"createdAt"`
}

type ProjectMemberMeResponse struct {
	Role                  string                    `json:"role"`
	Permissions           []db.ProjectPermission    `json:"permissions"`
	TaskPermissions       []db.TaskPermission       `json:"taskPermissions"`
	RepositoryPermissions []db.RepositoryPermission `json:"repositoryPermissions"`
	PrPermissions         []db.PrPermission         `json:"prPermissions"`
}

type RepositoryResponse struct {
	ID              pgtype.UUID        `json:"id"`
	Name            string             `json:"name"`
	URL             string             `json:"url"`
	Project         pgtype.UUID        `json:"project"`
	GitHostType     db.GithostType     `json:"gitHostType"`
	GitHostURL      string             `json:"gitHostUrl"`
	InternalID      int32              `json:"internalId"`
	AuthType        string             `json:"authType"`
	IsActive        bool               `json:"isActive"`
	DefaultBranch   pgtype.Text        `json:"defaultBranch"`
	SecretExpiresAt pgtype.Timestamptz `json:"secretExpiresAt"`
	CreatedAt       pgtype.Timestamptz `json:"createdAt"`
	UpdatedAt       pgtype.Timestamptz `json:"updatedAt"`
}
