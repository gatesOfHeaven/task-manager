package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
	"task-manager/pkg/redislib"
	"task-manager/pkg/workerlib"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type RegisterEndpoint struct{}

func (RegisterEndpoint) GetPath() string    { return "/api/v1/auth/register" }
func (RegisterEndpoint) GetMethod() string  { return "POST" }
func (RegisterEndpoint) GetSummary() string { return "Register a new user" }

func (RegisterEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.RegisterBody, pkg.None],
) httplib.Response[schemas.RegisterResponse] {
	ctx := context.Background()

	// Check duplicate email (outside transaction — read-only check).
	if _, err := req.Db().GetUserByEmail(ctx, req.Body.Email); err == nil {
		return httplib.Response[schemas.RegisterResponse]{
			StatusCode: http.StatusConflict,
			Message:    httplib.ResponseMessage{Code: "conflict", Text: "Email already exists"},
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return httplib.Response[schemas.RegisterResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: err.Error()}}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Body.Password), bcrypt.DefaultCost)
	if err != nil {
		return httplib.Response[schemas.RegisterResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: err.Error()}}
	}

	tx, err := dblib.DbCtx.Begin(ctx)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("register: begin tx")
		return httplib.Response[schemas.RegisterResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	defer tx.Rollback(ctx)

	q := db.New(tx)

	user, err := q.CreateUserWithPassword(ctx, db.CreateUserWithPasswordParams{
		Name:           req.Body.Name,
		Email:          req.Body.Email,
		HashedPassword: pgtype.Text{String: string(hash), Valid: true},
	})
	if err != nil {
		return httplib.Response[schemas.RegisterResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: err.Error()}}
	}

	// Seed 3 default user-scoped statuses.
	for _, name := range []string{"Backlog", "In Progress", "Done"} {
		if _, err := q.CreateUserStatus(ctx, db.CreateUserStatusParams{
			CreatedBy: user.ID,
			UserID:    user.ID,
			Name:      name,
		}); err != nil {
			loglib.Logger.Error().Err(err).Str("status", name).Msg("register: seed status")
			return httplib.Response[schemas.RegisterResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		loglib.Logger.Error().Err(err).Msg("register: commit tx")
		return httplib.Response[schemas.RegisterResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Generate verification token and enqueue email
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err == nil {
		token := hex.EncodeToString(tokenBytes)
		userIDStr := user.ID.String()
		ttl := 24 * time.Hour

		redislib.Client.Set(ctx, fmt.Sprintf("email_verify:%s", token), userIDStr, ttl)
		redislib.Client.Set(ctx, fmt.Sprintf("email_verify_user:%s", userIDStr), token, ttl)

		job := workerlib.Job{
			Type:    workerlib.JobTypeSendVerificationEmail,
			UserID:  userIDStr,
			Email:   user.Email,
			Name:    user.Name,
			Token:   token,
			Attempt: 0,
		}
		if payload, err := json.Marshal(job); err == nil {
			redislib.Client.LPush(ctx, workerlib.MailQueueKey, string(payload))
		}
	}

	return httplib.Response[schemas.RegisterResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "User registered"},
		Data: schemas.RegisterResponse{
			User: schemas.UserResponse{
				ID:        user.ID,
				Name:      user.Name,
				Email:     user.Email,
				CreatedAt: user.CreatedAt,
			},
		},
	}
}
