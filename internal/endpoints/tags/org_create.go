package tags

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type OrgCreateTagEndpoint struct{}

func (OrgCreateTagEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/tags" }
func (OrgCreateTagEndpoint) GetMethod() string  { return http.MethodPost }
func (OrgCreateTagEndpoint) GetSummary() string { return "Create an org tag" }

func (OrgCreateTagEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateTagBody, pkg.None],
) httplib.Response[schemas.TagResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)

	tag, err := dblib.Queries().CreateOrgTag(req.Ctx, db.CreateOrgTagParams{
		OrganizationID: org.ID,
		Name:           req.Body.Name,
		Color:          req.Body.Color,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.TagResponse](err)
	}

	return httplib.Response[schemas.TagResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Tag created"},
		Data:       tagResponse(tag),
	}
}
