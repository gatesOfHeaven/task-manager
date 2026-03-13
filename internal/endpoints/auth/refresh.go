package auth

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/middleware"
	"task-manager/pkg/redislib"

	"github.com/redis/go-redis/v9"
)

type RefreshEndpoint struct{}

func (RefreshEndpoint) GetPath() string    { return "/api/v1/auth/refresh" }
func (RefreshEndpoint) GetMethod() string  { return "POST" }
func (RefreshEndpoint) GetSummary() string { return "Refresh access token" }

func (RefreshEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.RefreshBody, pkg.None],
) httplib.Response[schemas.RefreshResponse] {
	invalid := httplib.Response[schemas.RefreshResponse]{
		StatusCode: http.StatusUnauthorized,
		Message:    httplib.ResponseMessage{Code: "unauthorized", Text: "Invalid or expired refresh token"},
	}

	payload, err := authlib.VerifyRefreshToken(req.Body.RefreshToken)
	if err != nil {
		return invalid
	}

	ctx := context.Background()
	key := "refresh:" + payload.JTI

	if _, err := redislib.Client.Get(ctx, key).Result(); err == redis.Nil {
		return invalid
	} else if err != nil {
		return httplib.Response[schemas.RefreshResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Rotate: delete old, issue new.
	redislib.Client.Del(ctx, key)

	newAccess, err := authlib.GenerateAccessToken(payload.UserID, payload.Email)
	if err != nil {
		return httplib.Response[schemas.RefreshResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	newRefresh, newJTI, err := authlib.GenerateRefreshToken(payload.UserID, payload.Email)
	if err != nil {
		return httplib.Response[schemas.RefreshResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	redislib.Client.Set(ctx, "refresh:"+newJTI, payload.UserID, envlib.JWTConfig.GetRefreshExpiry())

	// Rotate access token cookie.
	middleware.SetAccessTokenCookie(req.Ctx, newAccess, envlib.JWTConfig.GetAccessExpiry())

	return httplib.Response[schemas.RefreshResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Token refreshed"},
		Data: schemas.RefreshResponse{
			RefreshToken: newRefresh,
		},
	}
}
