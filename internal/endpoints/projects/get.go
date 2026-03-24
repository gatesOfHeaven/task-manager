package projects

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type GetProjectEndpoint struct{}

func (GetProjectEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}"
}
func (GetProjectEndpoint) GetMethod() string  { return http.MethodGet }
func (GetProjectEndpoint) GetSummary() string { return "Get a project by ID" }

func (GetProjectEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectResponse] {
	project := httplib.GetFromCtx[db.Project](req.Ctx)
	return httplib.Response[schemas.ProjectResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data: schemas.ProjectResponse{
			ID:           project.ID,
			Name:         project.Name,
			Description:  project.Description,
			Organization: project.Organization,
			Owner:        project.Owner,
			CreatedAt:    project.CreatedAt,
		},
	}
}
