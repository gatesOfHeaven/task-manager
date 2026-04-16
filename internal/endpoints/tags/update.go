package tags

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"

	"github.com/jackc/pgx/v5"
)

type UpdateTagEndpoint struct{}

func (UpdateTagEndpoint) GetPath() string    { return "/api/v1/tags/{tagId}" }
func (UpdateTagEndpoint) GetMethod() string  { return "PUT" }
func (UpdateTagEndpoint) GetSummary() string { return "Update a tag" }

func (UpdateTagEndpoint) Handle(
	req httplib.Request[schemas.TagPathParams, pkg.None, schemas.UpdateTagBody, pkg.None],
) httplib.Response[schemas.TagResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	tagID, err := conv.ParseUUID(req.PathParams.TagID)
	if err != nil {
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Tag not found"}}
	}
	callerID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := req.Db()
	existing, err := q.GetTagByID(ctx, tagID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Tag not found"}}
		}
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	if !isTagOwner(ctx, q, existing, callerID) {
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Access denied"}}
	}

	params := db.UpdateTagParams{
		ID:    tagID,
		Name:  existing.Name,
		Color: existing.Color,
	}
	if req.Body.Name != "" {
		params.Name = req.Body.Name
	}
	if req.Body.Color != "" {
		params.Color = req.Body.Color
	}

	tag, err := q.UpdateTag(ctx, params)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("update tag")
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.TagResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tag updated"},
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
