package schemas

import (
	"task-manager/internal/resources/dtos"

	"github.com/jackc/pgx/v5/pgtype"
)

// ── v1 auth schemas ───────────────────────────────────────────────────────────

type UserResponse struct {
	ID    pgtype.UUID `json:"id"`
	Name  string      `json:"name"`
	Email string      `json:"email"`
}

type AuthReqBody struct {
	Code string `json:"code" validate:"required,len=110"`
}

type AuthResponse struct {
	AccessToken  dtos.Token   `json:"accessToken" validate:"required"`
	RefreshToken dtos.Token   `json:"refreshToken" validate:"required"`
	User         dtos.UserDTO `json:"user" validate:"required"`
}

type RefreshTokenReqHeaders struct {
	RefreshToken string `cookie:"refresh_token" validate:"required"`
}
