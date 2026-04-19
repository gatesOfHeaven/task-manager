package tags

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type OrgDeleteTagEndpoint struct{}

func (OrgDeleteTagEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/tags/{tagId}" }
func (OrgDeleteTagEndpoint) GetMethod() string  { return http.MethodDelete }
func (OrgDeleteTagEndpoint) GetSummary() string { return "Delete an org tag" }

func (OrgDeleteTagEndpoint) Handle(
	req httplib.Request[schemas.OrgTagPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.TagResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)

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
	if existing.OrganizationID != org.ID {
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
