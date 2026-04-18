package tags

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type OrgListTagsEndpoint struct{}

func (OrgListTagsEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/tags" }
func (OrgListTagsEndpoint) GetMethod() string  { return http.MethodGet }
func (OrgListTagsEndpoint) GetSummary() string { return "List org tags" }

func (OrgListTagsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TagResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)

	dbTags, err := dblib.Queries().ListOrgTags(req.Ctx, org.ID)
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
