package statuses

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type ListOrgStatusesEndpoint struct{}

func (ListOrgStatusesEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/statuses" }
func (ListOrgStatusesEndpoint) GetMethod() string  { return "GET" }
func (ListOrgStatusesEndpoint) GetSummary() string { return "List statuses for an organization" }

func (ListOrgStatusesEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.StatusResponse] {
	ctx := context.Background()

	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[[]schemas.StatusResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}

	rows, err := req.Db().ListStatusesByOrganization(ctx, orgID)
	if err != nil {
		return httplib.Response[[]schemas.StatusResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.StatusResponse, len(rows))
	for i, s := range rows {
		result[i] = schemas.StatusResponse{
			ID:           s.ID,
			CreatedBy:    s.CreatedBy,
			Organization: s.Organization,
			UserID:       s.UserID,
			Name:         s.Name,
			Description:  s.Description,
			CreatedAt:    s.CreatedAt,
			UpdatedAt:    s.UpdatedAt,
		}
	}

	return httplib.Response[[]schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Statuses retrieved"},
		Data:       result,
	}
}
