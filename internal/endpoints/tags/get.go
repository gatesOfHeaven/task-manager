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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type GetTagEndpoint struct{}

func (GetTagEndpoint) GetPath() string    { return "/api/v1/tags/{tagId}" }
func (GetTagEndpoint) GetMethod() string  { return "GET" }
func (GetTagEndpoint) GetSummary() string { return "Get a tag by ID" }

func (GetTagEndpoint) Handle(
	req httplib.Request[schemas.TagPathParams, pkg.None, pkg.None, pkg.None],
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
	tag, err := q.GetTagByID(ctx, tagID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Tag not found"}}
		}
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	if !isTagOwner(ctx, q, tag, callerID) {
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "Access denied"}}
	}

	return httplib.Response[schemas.TagResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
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

// isTagOwner returns true if callerID owns the tag (user-scoped match or org member).
func isTagOwner(ctx context.Context, q *db.Queries, tag db.Tag, callerID pgtype.UUID) bool {
	if tag.UserID.Valid {
		return tag.UserID == callerID
	}
	if tag.OrganizationID.Valid {
		_, err := q.GetOrganizationMember(ctx, db.GetOrganizationMemberParams{
			Organization: tag.OrganizationID,
			User:         callerID,
		})
		return err == nil
	}
	return false
}
