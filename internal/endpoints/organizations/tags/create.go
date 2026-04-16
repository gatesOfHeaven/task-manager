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

type CreateOrgTagEndpoint struct{}

func (CreateOrgTagEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/tags" }
func (CreateOrgTagEndpoint) GetMethod() string  { return "POST" }
func (CreateOrgTagEndpoint) GetSummary() string { return "Create an org-scoped tag" }

func (CreateOrgTagEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, schemas.CreateTagBody, pkg.None],
) httplib.Response[schemas.TagResponse] {
	ctx := context.Background()
	_ = req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.TagResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}

	tag, err := req.Db().CreateTag(ctx, db.CreateTagParams{
		OrganizationID: orgID,
		Name:           req.Body.Name,
		Color:          req.Body.Color,
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("create org tag")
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
