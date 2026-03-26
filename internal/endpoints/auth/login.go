package auth

import (
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/internal/resources/utils"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/dblib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/redislib"

	"golang.org/x/crypto/bcrypt"
)

type LoginEndpoint struct{}

func (LoginEndpoint) GetPath() string    { return "/api/v1/auth/login" }
func (LoginEndpoint) GetMethod() string  { return http.MethodPost }
func (LoginEndpoint) GetSummary() string { return "Login with email and password" }

func (LoginEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.LoginBody, pkg.None],
) httplib.Response[schemas.LoginResponse] {
	invalid := httplib.Response[schemas.LoginResponse]{
		StatusCode: http.StatusUnauthorized,
		Message:    httplib.ResponseMessage{Code: "unauthorized", Text: "Invalid credentials"},
	}

	user, err := dblib.Queries().GetUserByEmail(req.Ctx, req.Body.Email)
	if err != nil {
		return invalid
	}
	if !user.HashedPassword.Valid {
		return invalid
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword.String), []byte(req.Body.Password)); err != nil {
		return invalid
	}

	userIDStr := user.ID.String()

	accessToken, err := authlib.GenerateAccessToken(userIDStr, user.Email)
	if err != nil {
		return httplib.ErrInternal[schemas.LoginResponse](err)
	}

	refreshToken, jti, err := authlib.GenerateRefreshToken(userIDStr, user.Email)
	if err != nil {
		return httplib.ErrInternal[schemas.LoginResponse](err)
	}

	redislib.Client.Set(req.Ctx, "refresh:"+jti, userIDStr, envlib.JWTConfig.GetRefreshExpiry())

	// Set access token in HttpOnly cookie.
	utils.SetAccessTokenCookie(req.Ctx, accessToken, envlib.JWTConfig.GetAccessExpiry())

	return httplib.Response[schemas.LoginResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Login successful"},
		Data: schemas.LoginResponse{
			RefreshToken: refreshToken,
			User: schemas.UserResponse{
				ID:        user.ID,
				Name:      user.Name,
				Email:     user.Email,
				CreatedAt: user.CreatedAt,
			},
		},
	}
}
