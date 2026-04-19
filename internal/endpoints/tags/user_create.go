package tags

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UserCreateTagEndpoint struct{}

func (UserCreateTagEndpoint) GetPath() string    { return "/api/v1/users/me/tags" }
func (UserCreateTagEndpoint) GetMethod() string  { return http.MethodPost }
func (UserCreateTagEndpoint) GetSummary() string { return "Create a personal tag" }

func (UserCreateTagEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateTagBody, pkg.None],
) httplib.Response[schemas.TagResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	tag, err := dblib.Queries().CreateUserTag(req.Ctx, db.CreateUserTagParams{
		UserID: me.ID,
		Name:   req.Body.Name,
		Color:  req.Body.Color,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.TagResponse](err)
	}

	return httplib.Response[schemas.TagResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tag created"},
		Data:       tagResponse(tag),
	}
}
