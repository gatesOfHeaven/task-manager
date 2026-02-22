package schemas

type CheckEmailReqQuery struct {
	Email string `query:"email" validate:"required,email"`
}

type SendAuthCodeReqBody struct {
	Email string `json:"email" validate:"required,email"`
}

type VerifyEmailReqBody struct {
	Email    string `json:"email" validate:"required,email"`
	Name     string `json:"name" validate:"required"`
	Code     string `json:"code" validate:"required,len=6"`
	Password string `json:"password" validate:"required,min=8,max=64"`
}