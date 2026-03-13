package schemas

import (
	"task-manager/internal/resources/dtos"

	"github.com/jackc/pgx/v5/pgtype"
)

// ── v1 auth schemas ───────────────────────────────────────────────────────────

type RegisterBody struct {
	Name     string `json:"name"     validate:"required"`
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginBody struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RefreshBody struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LogoutBody struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type UserResponse struct {
	ID        pgtype.UUID        `json:"id"`
	Name      string             `json:"name"`
	Email     string             `json:"email"`
	CreatedAt pgtype.Timestamptz `json:"created_at"`
}

type RegisterResponse struct {
	User UserResponse `json:"user"`
}

type LoginResponse struct {
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
}

type RefreshResponse struct {
	RefreshToken string `json:"refresh_token"`
}

type AuthByOTPReqBody struct {
	Code string `json:"code" validate:"required,len=110"`
}

type AuthByOTPResBody struct {
	AccessToken  dtos.Token   `json:"accessToken" validate:"required"`
	RefreshToken dtos.Token   `json:"refreshToken" validate:"required"`
	User         dtos.UserDTO `json:"user" validate:"required"`
}

type KeycloakOIDCTokensResBody struct {
	AccessToken      string `json:"access_token" validate:"required"`
	ExpiresIn        int64  `json:"expires_in" validate:"required"`
	RefreshExpiresIn int64  `json:"refresh_expires_in" validate:"required"`
	RefreshToken     string `json:"refresh_token" validate:"required"`
	TokenType        string `json:"token_type" validate:"required"`
	IdToken          string `json:"id_token" validate:"required"`
	NotBeforePolicy  int64  `json:"not-before-policy" validate:"required"`
	SessionState     string `json:"session_state" validate:"required"`
	Scope            string `json:"scope" validate:"required"`
}
