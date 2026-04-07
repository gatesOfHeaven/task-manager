package dtos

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

func (u UserDTO) GetName() string {
	return u.FirstName + " " + u.LastName
}