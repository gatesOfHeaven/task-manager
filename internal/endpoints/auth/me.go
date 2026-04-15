package auth

import (
	"net/http"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type MeEndpoint struct{}

func (MeEndpoint) GetPath() string    { return "/api/v1/auth" }
func (MeEndpoint) GetMethod() string  { return http.MethodGet }
func (MeEndpoint) GetSummary() string { return "Get authenticated user information" }

func (MeEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.UserResponse] {
	me := httplib.Resolve[dtos.UserDTO](req.Ctx)
	return httplib.Response[schemas.UserResponse]{
		Data: schemas.UserResponse{
			ID:    me.GetUUID(),
			Name:  me.GetName(),
			Email: me.Email,
		},
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Authenticated user retrieved successfully"},
	}
}
