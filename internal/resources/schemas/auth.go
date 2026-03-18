package schemas

import "task-manager/internal/resources/dtos"

type AuthByOTPReqBody struct {
	Code string `json:"code" validate:"required,len=110"`
}

type RefreshTokensReqBody struct {
	RefreshToken string `json:"refreshToken" validate:"required"`
}

type AuthResBody struct {
	AccessToken  dtos.Token   `json:"accessToken" validate:"required"`
	RefreshToken dtos.Token   `json:"refreshToken" validate:"required"`
	User         dtos.UserDTO `json:"user" validate:"required"`
}