package schemas

import "github.com/jackc/pgx/v5/pgtype"

type CreateStatusBody struct {
	Name        string `json:"name"        validate:"required"`
	Description string `json:"description"`
}

type UpdateStatusBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type OrgStatusPathParams struct {
	OrgID    string `path:"orgId"    validate:"required,uuid"`
	StatusID string `path:"statusId" validate:"required,uuid"`
}

type UserStatusPathParams struct {
	StatusID string `path:"statusId" validate:"required,uuid"`
}

type ReorderStatusesBody struct {
	OrderedIDs []string `json:"orderedIDs" validate:"required"`
}

type StatusResponse struct {
	ID           pgtype.UUID        `json:"id"`
	Organization pgtype.UUID        `json:"organization"`
	CreatedBy    pgtype.UUID        `json:"createdBy"`
	IsDefault    bool               `json:"isDefault"`
	Name         string             `json:"name"`
	Description  pgtype.Text        `json:"description"`
	CreatedAt    pgtype.Timestamptz `json:"createdAt"`
	UpdatedAt    pgtype.Timestamptz `json:"updatedAt"`
}
