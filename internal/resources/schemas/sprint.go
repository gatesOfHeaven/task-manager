package schemas

import "github.com/jackc/pgx/v5/pgtype"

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

type SprintPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	SprintID  string `path:"sprintId"  validate:"required,uuid"`
}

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
