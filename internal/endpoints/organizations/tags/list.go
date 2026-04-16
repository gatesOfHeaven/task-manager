package tags

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type ListOrgTagsEndpoint struct{}

func (ListOrgTagsEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/tags" }
func (ListOrgTagsEndpoint) GetMethod() string  { return "GET" }
func (ListOrgTagsEndpoint) GetSummary() string { return "List tags for an organization" }

func (ListOrgTagsEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TagResponse] {
	ctx := context.Background()

	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[[]schemas.TagResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}

	rows, err := req.Db().ListTagsByOrganization(ctx, orgID)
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
