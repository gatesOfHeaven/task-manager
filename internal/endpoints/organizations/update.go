package organizations

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UpdateOrgEndpoint struct{}

func (UpdateOrgEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}" }
func (UpdateOrgEndpoint) GetMethod() string  { return http.MethodPatch }
func (UpdateOrgEndpoint) GetSummary() string { return "Update an organization" }

func (UpdateOrgEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.UpdateOrgBody, pkg.None],
) httplib.Response[schemas.OrgResponse] {
	existing := httplib.Resolve[db.Organization](req.Ctx)

	// Merge: keep existing values for fields not provided.
	name := existing.Name
	if req.Body.Name != "" {
		name = req.Body.Name
	}
	description := existing.Description
	if req.Body.Description != "" {
		description = dblib.NullText(req.Body.Description)
	}

	org, err := dblib.Queries().UpdateOrganization(req.Ctx, db.UpdateOrganizationParams{
		ID:          existing.ID,
		Name:        name,
		Description: description,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.OrgResponse](err)
	}

	return httplib.Response[schemas.OrgResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Organization updated"},
		Data: schemas.OrgResponse{
			ID:          org.ID,
			Name:        org.Name,
			Description: org.Description,
			Owner:       org.Owner,
			CreatedAt:   org.CreatedAt,
		},
	}
}
