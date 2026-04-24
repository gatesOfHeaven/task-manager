package schemas

import "github.com/jackc/pgx/v5/pgtype"

type CreateSprintBody struct {
	Name        string `json:"name"        validate:"required"`
	Description string `json:"description"`
	StartDate   string `json:"startDate"   validate:"required"`
	EndDate     string `json:"endDate"     validate:"required"`
}

type UpdateSprintBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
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
	StartDate   pgtype.Timestamptz `json:"startDate"`
	EndDate     pgtype.Timestamptz `json:"endDate"`
	CreatedAt   pgtype.Timestamptz `json:"createdAt"`
	UpdatedAt   pgtype.Timestamptz `json:"updatedAt"`
}
