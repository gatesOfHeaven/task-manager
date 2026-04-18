package tags

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UserDeleteTagEndpoint struct{}

func (UserDeleteTagEndpoint) GetPath() string    { return "/api/v1/users/me/tags/{tagId}" }
func (UserDeleteTagEndpoint) GetMethod() string  { return http.MethodDelete }
func (UserDeleteTagEndpoint) GetSummary() string { return "Delete a personal tag" }

func (UserDeleteTagEndpoint) Handle(
	req httplib.Request[schemas.UserTagPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.TagResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	tagID, err := dblib.ParseUUID(req.PathParams.TagID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.TagResponse]("Invalid tag ID")
	}

	q := dblib.Queries()

	existing, err := q.GetTagByID(req.Ctx, tagID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.TagResponse]("Tag not found")
		}
		return httplib.ErrInternal[schemas.TagResponse](err)
	}
	if existing.UserID != me.ID {
		return httplib.ErrNotFound[schemas.TagResponse]("Tag not found")
	}

	deleted, err := q.DeleteTag(req.Ctx, tagID)
	if err != nil {
		return httplib.ErrInternal[schemas.TagResponse](err)
	}

	return httplib.Response[schemas.TagResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tag deleted"},
		Data:       tagResponse(deleted),
	}
}
