package tags

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UserListTagsEndpoint struct{}

func (UserListTagsEndpoint) GetPath() string    { return "/api/v1/users/me/tags" }
func (UserListTagsEndpoint) GetMethod() string  { return http.MethodGet }
func (UserListTagsEndpoint) GetSummary() string { return "List personal tags" }

func (UserListTagsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TagResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	dbTags, err := dblib.Queries().ListUserTags(req.Ctx, me.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.TagResponse](err)
	}

	response := make([]schemas.TagResponse, len(dbTags))
	for i, t := range dbTags {
		response[i] = tagResponse(t)
	}

	return httplib.Response[[]schemas.TagResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tags retrieved"},
		Data:       response,
	}
}
