package tags

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type CreateUserTagEndpoint struct{}

func (CreateUserTagEndpoint) GetPath() string    { return "/api/v1/tags" }
func (CreateUserTagEndpoint) GetMethod() string  { return "POST" }
func (CreateUserTagEndpoint) GetSummary() string { return "Create a personal tag" }

func (CreateUserTagEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateTagBody, pkg.None],
) httplib.Response[schemas.TagResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	tag, err := req.Db().CreateUserTag(ctx, db.CreateUserTagParams{
		UserID: userID,
		Name:   req.Body.Name,
		Color:  req.Body.Color,
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create user tag")
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.TagResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tag created"},
		Data: schemas.TagResponse{
			ID:             tag.ID,
			OrganizationID: tag.OrganizationID,
			UserID:         tag.UserID,
			Name:           tag.Name,
			Color:          tag.Color,
			CreatedAt:      tag.CreatedAt,
		},
	}
}
