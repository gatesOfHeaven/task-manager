package auth

import (
	"context"
	"fmt"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/redislib"

	"github.com/jackc/pgx/v5/pgtype"
)

type VerifyEmailEndpoint struct{}

func (VerifyEmailEndpoint) GetPath() string    { return "/api/v1/auth/verify-email" }
func (VerifyEmailEndpoint) GetMethod() string  { return "GET" }
func (VerifyEmailEndpoint) GetSummary() string { return "Verify email address via token" }

func (VerifyEmailEndpoint) Handle(
	req httplib.Request[pkg.None, schemas.VerifyEmailQuery, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	ctx := context.Background()
	token := req.QueryParams.Token

	userIDStr, err := redislib.Client.Get(ctx, fmt.Sprintf("email_verify:%s", token)).Result()
	if err != nil {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusBadRequest,
			Message:    httplib.ResponseMessage{Code: "token-invalid", Text: "Token is invalid or has expired"},
		}
	}

	var userID pgtype.UUID
	if err := userID.Scan(userIDStr); err != nil {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusInternalServerError,
			Message:    httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"},
		}
	}

	q := req.Db()
	if err := q.MarkEmailVerified(ctx, userID); err != nil {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusInternalServerError,
			Message:    httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"},
		}
	}

	redislib.Client.Del(ctx,
		fmt.Sprintf("email_verify:%s", token),
		fmt.Sprintf("email_verify_user:%s", userIDStr),
	)

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Email verified successfully"},
	}
}
