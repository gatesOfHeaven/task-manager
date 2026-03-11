package projects

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type ListProjectsEndpoint struct{}

func (ListProjectsEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects" }
func (ListProjectsEndpoint) GetMethod() string  { return "GET" }
func (ListProjectsEndpoint) GetSummary() string { return "List projects in an organization" }

func (ListProjectsEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.ProjectResponse] {
	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[[]schemas.ProjectResponse]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}

	projects, err := req.Db().ListProjectsByOrganization(context.Background(), orgID)
	if err != nil {
		return httplib.Response[[]schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.ProjectResponse, 0, len(projects))
	for _, p := range projects {
		result = append(result, schemas.ProjectResponse{
			ID:           p.ID,
			Name:         p.Name,
			Description:  p.Description,
			Organization: p.Organization,
			Owner:        p.Owner,
			CreatedAt:    p.CreatedAt,
		})
	}

	return httplib.Response[[]schemas.ProjectResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data:       result,
	}
}
