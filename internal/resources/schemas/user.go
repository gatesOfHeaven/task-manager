package schemas

import "github.com/jackc/pgx/v5/pgtype"

type UserSearchQuery struct {
	Email string `query:"email"`
}

type UserSearchResponse struct {
	ID    pgtype.UUID `json:"id"`
	Name  string      `json:"name"`
	Email string      `json:"email"`
}

type UserMeResponse struct {
	ID        pgtype.UUID        `json:"id"`
	Name      string             `json:"name"`
	Email     string             `json:"email"`
	CreatedAt pgtype.Timestamptz `json:"created_at"`
}
