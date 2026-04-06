package auth

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type ResendVerificationEndpoint struct{}

func (ResendVerificationEndpoint) GetPath() string    { return "/api/v1/auth/resend-verification" }
func (ResendVerificationEndpoint) GetMethod() string  { return "POST" }
func (ResendVerificationEndpoint) GetSummary() string { return "Resend email verification link" }

func (ResendVerificationEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.ResendVerificationBody, pkg.None],
) httplib.Response[pkg.None] {
	ctx := context.Background()
	q := req.Db()

	user, err := q.GetUserByEmail(ctx, req.Body.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[pkg.None]{
				StatusCode: http.StatusNotFound,
				Message:    httplib.ResponseMessage{Code: "not-found", Text: "User not found"},
			}
		}
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusInternalServerError,
			Message:    httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"},
		}
	}

	if user.EmailVerified {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusBadRequest,
			Message:    httplib.ResponseMessage{Code: "already-verified", Text: "Email is already verified"},
		}
	}

	if err := enqueueVerificationEmail(ctx, user.ID.String(), user.Email, user.Name); err != nil {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusInternalServerError,
			Message:    httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"},
		}
	}

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Verification email sent"},
	}
}
