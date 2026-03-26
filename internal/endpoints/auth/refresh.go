package auth

import (
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/internal/resources/utils"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/redislib"

	"github.com/redis/go-redis/v9"
)

type RefreshEndpoint struct{}

func (RefreshEndpoint) GetPath() string    { return "/api/v1/auth/refresh" }
func (RefreshEndpoint) GetMethod() string  { return http.MethodPost }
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

	key := "refresh:" + payload.JTI

	if _, err := redislib.Client.Get(req.Ctx, key).Result(); err == redis.Nil {
		return invalid
	} else if err != nil {
		return httplib.ErrInternal[schemas.RefreshResponse](err)
	}

	// Rotate: delete old, issue new.
	redislib.Client.Del(req.Ctx, key)

	newAccess, err := authlib.GenerateAccessToken(payload.UserID, payload.Email)
	if err != nil {
		return httplib.ErrInternal[schemas.RefreshResponse](err)
	}

	newRefresh, newJTI, err := authlib.GenerateRefreshToken(payload.UserID, payload.Email)
	if err != nil {
		return httplib.ErrInternal[schemas.RefreshResponse](err)
	}

	redislib.Client.Set(req.Ctx, "refresh:"+newJTI, payload.UserID, envlib.JWTConfig.GetRefreshExpiry())

	// Rotate access token cookie.
	utils.SetAccessTokenCookie(req.Ctx, newAccess, envlib.JWTConfig.GetAccessExpiry())

	return httplib.Response[schemas.RefreshResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Token refreshed"},
		Data: schemas.RefreshResponse{
			RefreshToken: newRefresh,
		},
	}
}
