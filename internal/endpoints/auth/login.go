package auth

import (
	"context"
	"fmt"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/middleware"
	"task-manager/pkg/redislib"

	"golang.org/x/crypto/bcrypt"
)

type LoginEndpoint struct{}

func (LoginEndpoint) GetPath() string    { return "/api/v1/auth/login" }
func (LoginEndpoint) GetMethod() string  { return "POST" }
func (LoginEndpoint) GetSummary() string { return "Login with email and password" }

func (LoginEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.LoginBody, pkg.None],
) httplib.Response[schemas.LoginResponse] {
	invalid := httplib.Response[schemas.LoginResponse]{
		StatusCode: http.StatusUnauthorized,
		Message:    httplib.ResponseMessage{Code: "unauthorized", Text: "Invalid credentials"},
	}

	q := req.Db()
	ctx := context.Background()

	user, err := q.GetUserByEmail(ctx, req.Body.Email)
	if err != nil {
		return invalid
	}
	if !user.HashedPassword.Valid {
		return invalid
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword.String), []byte(req.Body.Password)); err != nil {
		return invalid
	}

	if !user.EmailVerified {
		userIDStr := conv.UUIDToString(user.ID)
		tokenExists := redislib.Client.Exists(ctx, fmt.Sprintf("email_verify_user:%s", userIDStr)).Val() > 0
		if tokenExists {
			return httplib.Response[schemas.LoginResponse]{
				StatusCode: http.StatusForbidden,
				Message:    httplib.ResponseMessage{Code: "email-not-verified", Text: "Please verify your email address before logging in"},
			}
		}
		enqueueVerificationEmail(ctx, userIDStr, user.Email, user.Name)
		return httplib.Response[schemas.LoginResponse]{
			StatusCode: http.StatusForbidden,
			Message:    httplib.ResponseMessage{Code: "email-not-verified", Text: "Please verify your email address before logging in"},
		}
	}

	userIDStr := conv.UUIDToString(user.ID)

	accessToken, err := authlib.GenerateAccessToken(userIDStr, user.Email)
	if err != nil {
		return httplib.Response[schemas.LoginResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	refreshToken, _, err := authlib.GenerateRefreshToken(userIDStr, user.Email)
	if err != nil {
		return httplib.Response[schemas.LoginResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	middleware.SetAccessTokenCookie(req.Ctx, accessToken, envlib.JWTConfig.GetAccessExpiry())
	middleware.SetRefreshTokenCookie(req.Ctx, refreshToken, envlib.JWTConfig.GetRefreshExpiry())

	return httplib.Response[schemas.LoginResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Login successful"},
		Data: schemas.LoginResponse{
			User: schemas.UserResponse{
				ID:        user.ID,
				Name:      user.Name,
				Email:     user.Email,
				CreatedAt: user.CreatedAt,
			},
		},
	}
}
