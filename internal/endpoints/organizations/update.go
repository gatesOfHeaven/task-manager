package organizations

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type UpdateOrgEndpoint struct{}

func (UpdateOrgEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}" }
func (UpdateOrgEndpoint) GetMethod() string  { return "PATCH" }
func (UpdateOrgEndpoint) GetSummary() string { return "Update an organization" }

func (UpdateOrgEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, schemas.UpdateOrgBody, pkg.None],
) httplib.Response[schemas.OrgResponse] {
	ctx := context.Background()
	q := req.Db()

	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Organization not found"}}
	}

	existing, err := q.GetOrganizationByID(ctx, orgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Organization not found"}}
		}
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Merge: keep existing values for fields not provided.
	name := existing.Name
	if req.Body.Name != "" {
		name = req.Body.Name
	}
	description := existing.Description
	if req.Body.Description != "" {
		description = conv.NullText(req.Body.Description)
	}

	org, err := q.UpdateOrganization(ctx, db.UpdateOrganizationParams{
		ID:          orgID,
		Name:        name,
		Description: description,
	})
	if err != nil {
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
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
