package tags

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UserUpdateTagEndpoint struct{}

func (UserUpdateTagEndpoint) GetPath() string    { return "/api/v1/users/me/tags/{tagId}" }
func (UserUpdateTagEndpoint) GetMethod() string  { return http.MethodPatch }
func (UserUpdateTagEndpoint) GetSummary() string { return "Update a personal tag" }

func (UserUpdateTagEndpoint) Handle(
	req httplib.Request[schemas.UserTagPathParams, pkg.None, schemas.UpdateTagBody, pkg.None],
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

	name := existing.Name
	if req.Body.Name != "" {
		name = req.Body.Name
	}
	color := existing.Color
	if req.Body.Color != "" {
		color = req.Body.Color
	}

	updated, err := q.UpdateTag(req.Ctx, db.UpdateTagParams{
		ID:    tagID,
		Name:  name,
		Color: color,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.TagResponse](err)
	}

	return httplib.Response[schemas.TagResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tag updated"},
		Data:       tagResponse(updated),
	}
}
