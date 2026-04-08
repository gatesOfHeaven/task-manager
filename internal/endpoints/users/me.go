package users

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type GetUserMeEndpoint struct{}

func (GetUserMeEndpoint) GetPath() string    { return "/api/v1/users/me" }
func (GetUserMeEndpoint) GetMethod() string  { return "GET" }
func (GetUserMeEndpoint) GetSummary() string { return "Get authenticated user's profile" }

func (GetUserMeEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.UserMeResponse] {
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)
	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.UserMeResponse]{
			StatusCode: http.StatusInternalServerError,
			Message:    httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"},
		}
	}

	user, err := req.Db().GetUserByID(context.Background(), userID)
	if err != nil {
		return httplib.Response[schemas.UserMeResponse]{
			StatusCode: http.StatusNotFound,
			Message:    httplib.ResponseMessage{Code: "not-found", Text: "User not found"},
		}
	}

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
