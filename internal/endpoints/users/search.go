package users

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type SearchUsersEndpoint struct{}

func (SearchUsersEndpoint) GetPath() string    { return "/api/v1/users" }
func (SearchUsersEndpoint) GetMethod() string  { return http.MethodGet }
func (SearchUsersEndpoint) GetSummary() string { return "Search users by email prefix" }

func (SearchUsersEndpoint) Handle(
	req httplib.Request[pkg.None, schemas.UserSearchQuery, pkg.None, pkg.None],
) httplib.Response[[]schemas.UserSearchResponse] {
	if req.QueryParams.Email == "" {
		return httplib.Response[[]schemas.UserSearchResponse]{
			StatusCode: http.StatusOK,
			Message:    httplib.ResponseMessage{Code: "success", Text: "Users retrieved"},
			Data:       []schemas.UserSearchResponse{},
		}
	}

	q := dblib.Queries()
	users, err := q.SearchUsersByEmail(context.Background(), db.SearchUsersByEmailParams{
		Column1: pgtype.Text{String: req.QueryParams.Email, Valid: true},
		ID:      httplib.Resolve[db.User](req.Ctx).ID,
	})
	if err != nil {
		return httplib.ErrInternal[[]schemas.UserSearchResponse](err)
	}

	result := make([]schemas.UserSearchResponse, len(users))
	for i, u := range users {
		result[i] = schemas.UserSearchResponse{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.Email,
		}
	}

	return httplib.Response[[]schemas.UserSearchResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Users retrieved"},
		Data:       result,
	}
}
