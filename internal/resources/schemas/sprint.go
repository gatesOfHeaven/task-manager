package schemas

import "github.com/jackc/pgx/v5/pgtype"

// ── Path params ───────────────────────────────────────────────────────────────

type SprintPathParams struct {
	OrgID     string `path:"orgId"     validate:"required"`
	ProjectID string `path:"projectId" validate:"required"`
	SprintID  string `path:"sprintId"  validate:"required"`
}

type SprintTaskPathParams struct {
	OrgID     string `path:"orgId"     validate:"required"`
	ProjectID string `path:"projectId" validate:"required"`
	SprintID  string `path:"sprintId"  validate:"required"`
	TaskID    string `path:"taskId"    validate:"required"`
}

// ── Query params ──────────────────────────────────────────────────────────────

type ListSprintsQueryParams struct {
	Active bool `query:"active"`
}

// ── Request bodies ────────────────────────────────────────────────────────────

type CreateSprintBody struct {
	Name        string `json:"name"        validate:"required"`
	Description string `json:"description"`
	StartDate   string `json:"start_date"  validate:"required"`
	EndDate     string `json:"end_date"    validate:"required"`
}

type UpdateSprintBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type SprintResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Project     pgtype.UUID        `json:"project"`
	Name        string             `json:"name"`
	Description pgtype.Text        `json:"description"`
	StartDate   pgtype.Timestamptz `json:"start_date"`
	EndDate     pgtype.Timestamptz `json:"end_date"`
	CreatedAt   pgtype.Timestamptz `json:"created_at"`
	UpdatedAt   pgtype.Timestamptz `json:"updated_at"`
}
