package schemas

import "github.com/jackc/pgx/v5/pgtype"

// ── Path params ───────────────────────────────────────────────────────────────

type StatusPathParams struct {
	StatusID string `path:"statusId" validate:"required"`
}

// ── Request bodies ────────────────────────────────────────────────────────────

type CreateStatusBody struct {
	Name        string `json:"name"        validate:"required"`
	Description string `json:"description"`
}

type UpdateStatusBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type StatusResponse struct {
	ID           pgtype.UUID        `json:"id"`
	CreatedBy    pgtype.UUID        `json:"created_by"`
	Organization pgtype.UUID        `json:"organization"`
	UserID       pgtype.UUID        `json:"user_id"`
	Name         string             `json:"name"`
	Description  pgtype.Text        `json:"description"`
	CreatedAt    pgtype.Timestamptz `json:"created_at"`
	UpdatedAt    pgtype.Timestamptz `json:"updated_at"`
}
