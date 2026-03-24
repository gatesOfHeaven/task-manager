package auth

import (
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type RegisterEndpoint struct{}

func (RegisterEndpoint) GetPath() string    { return "/api/v1/auth/register" }
func (RegisterEndpoint) GetMethod() string  { return http.MethodPost }
func (RegisterEndpoint) GetSummary() string { return "Register a new user" }

func (RegisterEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.RegisterBody, pkg.None],
) httplib.Response[schemas.RegisterResponse] {
	q := dblib.Queries()

	// Check duplicate email.
	if _, err := q.GetUserByEmail(req.Ctx, req.Body.Email); err == nil {
		return httplib.Response[schemas.RegisterResponse]{
			StatusCode: http.StatusConflict,
			Message:    httplib.ResponseMessage{Code: "conflict", Text: "Email already exists"},
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return httplib.ErrInternal[schemas.RegisterResponse](err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Body.Password), bcrypt.DefaultCost)
	if err != nil {
		return httplib.ErrInternal[schemas.RegisterResponse](err)
	}

	user, err := q.CreateUserWithPassword(req.Ctx, db.CreateUserWithPasswordParams{
		Name:           req.Body.Name,
		Email:          req.Body.Email,
		HashedPassword: pgtype.Text{String: string(hash), Valid: true},
	})
	if err != nil {
		return httplib.ErrInternal[schemas.RegisterResponse](err)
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
