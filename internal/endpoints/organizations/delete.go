package organizations

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type DeleteOrgEndpoint struct{}

func (DeleteOrgEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}" }
func (DeleteOrgEndpoint) GetMethod() string  { return "DELETE" }
func (DeleteOrgEndpoint) GetSummary() string { return "Soft-delete an organization" }

func (DeleteOrgEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.ErrNotFound("Organization not found")
	}

	if _, err := req.Db().DeleteOrganization(context.Background(), orgID); err != nil {
		return httplib.ErrInternal()
	}

	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
