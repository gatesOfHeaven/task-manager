package users

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type GetUserMeEndpoint struct{}

func (GetUserMeEndpoint) GetPath() string    { return "/api/v1/users/me" }
func (GetUserMeEndpoint) GetMethod() string  { return http.MethodGet }
func (GetUserMeEndpoint) GetSummary() string { return "Get authenticated user's profile" }

func (GetUserMeEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.UserMeResponse] {
	user := httplib.Resolve[db.User](req.Ctx)
	return httplib.Response[schemas.UserMeResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data: schemas.UserMeResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
		},
	}
}
