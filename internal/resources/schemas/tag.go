package schemas

import "github.com/jackc/pgx/v5/pgtype"

// ── Path params ───────────────────────────────────────────────────────────────

type TagPathParams struct {
	TagID string `path:"tagId" validate:"required"`
}

// ── Request bodies ────────────────────────────────────────────────────────────

type CreateTagBody struct {
	Name  string `json:"name"  validate:"required"`
	Color string `json:"color" validate:"required"`
}

type UpdateTagBody struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type TagResponse struct {
	ID             pgtype.UUID        `json:"id"`
	OrganizationID pgtype.UUID        `json:"organization_id"`
	UserID         pgtype.UUID        `json:"user_id"`
	Name           string             `json:"name"`
	Color          string             `json:"color"`
	CreatedAt      pgtype.Timestamptz `json:"created_at"`
}
