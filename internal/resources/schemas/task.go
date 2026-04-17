package schemas

import "github.com/jackc/pgx/v5/pgtype"

// ── Request bodies ────────────────────────────────────────────────────────────

type CreateSprintTaskBody struct {
	Title       string `json:"title"       validate:"required"`
	StatusID    string `json:"status_id"   validate:"required,uuid"`
	Description string `json:"description"`
	ParentID    string `json:"parent_id"   validate:"omitempty,uuid"`
}

// ── Path params ───────────────────────────────────────────────────────────────

type SprintTaskPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	SprintID  string `path:"sprintId"  validate:"required,uuid"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type TaskResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Sprint      pgtype.UUID        `json:"sprint"`
	Parent      pgtype.UUID        `json:"parent"`
	Title       string             `json:"title"`
	Status      pgtype.UUID        `json:"status"`
	Description pgtype.Text        `json:"description"`
	CreatedBy   pgtype.UUID        `json:"created_by"`
	CreatedAt   pgtype.Timestamptz `json:"created_at"`
	UpdatedAt   pgtype.Timestamptz `json:"updated_at"`
}
