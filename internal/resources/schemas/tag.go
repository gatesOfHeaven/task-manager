package schemas

import "github.com/jackc/pgx/v5/pgtype"

type CreateTagBody struct {
	Name  string `json:"name"  validate:"required"`
	Color string `json:"color" validate:"required"`
}

type UpdateTagBody struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type OrgTagPathParams struct {
	OrgID string `path:"orgId" validate:"required,uuid"`
	TagID string `path:"tagId" validate:"required,uuid"`
}

type UserTagPathParams struct {
	TagID string `path:"tagId" validate:"required,uuid"`
}

type TagResponse struct {
	ID             pgtype.UUID        `json:"id"`
	OrganizationID pgtype.UUID        `json:"organization_id"`
	UserID         pgtype.UUID        `json:"user_id"`
	Name           string             `json:"name"`
	Color          string             `json:"color"`
	CreatedAt      pgtype.Timestamptz `json:"created_at"`
}
