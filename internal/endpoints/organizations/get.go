package organizations

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type GetOrgEndpoint struct{}

func (GetOrgEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}" }
func (GetOrgEndpoint) GetMethod() string  { return "GET" }
func (GetOrgEndpoint) GetSummary() string { return "Get an organization by ID" }

func (GetOrgEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.OrgResponse] {
	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Organization not found"}}
	}

	org, err := req.Db().GetOrganizationByID(context.Background(), orgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Organization not found"}}
		}
		return httplib.Response[schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[schemas.OrgResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data: schemas.OrgResponse{
			ID:          org.ID,
			Name:        org.Name,
			Description: org.Description,
			Owner:       org.Owner,
			CreatedAt:   org.CreatedAt,
		},
	}
}
