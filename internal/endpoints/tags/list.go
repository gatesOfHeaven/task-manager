package tags

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type ListUserTagsEndpoint struct{}

func (ListUserTagsEndpoint) GetPath() string    { return "/api/v1/tags" }
func (ListUserTagsEndpoint) GetMethod() string  { return "GET" }
func (ListUserTagsEndpoint) GetSummary() string { return "List my personal tags" }

func (ListUserTagsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TagResponse] {
	ctx := context.Background()
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[[]schemas.TagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	rows, err := req.Db().ListTagsByUser(ctx, userID)
	if err != nil {
		return httplib.Response[[]schemas.TagResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.TagResponse, len(rows))
	for i, t := range rows {
		result[i] = schemas.TagResponse{
			ID:             t.ID,
			OrganizationID: t.OrganizationID,
			UserID:         t.UserID,
			Name:           t.Name,
			Color:          t.Color,
			CreatedAt:      t.CreatedAt,
		}
	}

	return httplib.Response[[]schemas.TagResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tags retrieved"},
		Data:       result,
	}
}
