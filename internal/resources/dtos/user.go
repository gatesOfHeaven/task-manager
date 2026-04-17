package dtos

import (
	"task-manager/pkg/dblib"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type UserDTO struct {
	ID              string `json:"id" validate:"required"`
	Username        string `json:"username" validate:"required"`
	FirstName       string `json:"firstName" validate:"required"`
	LastName        string `json:"lastName" validate:"required"`
	Email           string `json:"email" validate:"required,email"`
	IsEmailVerified bool   `json:"isEmailVerified" validate:"required"`
}

type Token struct {
	Type      string `json:"type" validate:"required"`
	ExpiresIn int64  `json:"expiresIn" validate:"required"`
	Value     string `json:"value" validate:"required"`
}

func (t Token) ExpiresInDuration() time.Duration {
	return time.Duration(t.ExpiresIn) * time.Second
}

func (u UserDTO) GetName() string {
	return u.FirstName + " " + u.LastName
}

func (u UserDTO) GetUUID() pgtype.UUID {
	uuid, _ := dblib.ParseUUID(u.ID)
	return uuid
}