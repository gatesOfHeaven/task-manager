package projects

import (
	"database/sql"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListProjectsEndpoint struct{}

func (ListProjectsEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects" }
func (ListProjectsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListProjectsEndpoint) GetSummary() string { return "List projects in an organization" }

func (e ListProjectsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.ProjectResponse] {
	orgID := httplib.GetFromCtx[db.Organization](req.Ctx).ID
	projects, err := dblib.Queries().ListProjectsByOrganization(req.Ctx, orgID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.successResponse([]db.Project{})
		}
		return httplib.ErrInternal[[]schemas.ProjectResponse](err)
	}
	return e.successResponse(projects)
}

func (ListProjectsEndpoint) successResponse(projects []db.Project) httplib.Response[[]schemas.ProjectResponse] {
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
