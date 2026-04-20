package projects

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UpdateProjectEndpoint struct{}

func (UpdateProjectEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}"
}
func (UpdateProjectEndpoint) GetMethod() string  { return http.MethodPatch }
func (UpdateProjectEndpoint) GetSummary() string { return "Update a project" }

func (UpdateProjectEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.UpdateProjectBody, pkg.None],
) httplib.Response[schemas.ProjectResponse] {
	existing := httplib.Resolve[db.Project](req.Ctx)
	name := existing.Name
	if req.Body.Name != "" {
		name = req.Body.Name
	}
	description := existing.Description
	if req.Body.Description != "" {
		description = dblib.NullText(req.Body.Description)
	}

	project, err := dblib.Queries().UpdateProject(req.Ctx, db.UpdateProjectParams{
		ID:          existing.ID,
		Name:        name,
		Description: description,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectResponse](err)
	}

	return httplib.Response[schemas.ProjectResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Project updated"},
		Data: schemas.ProjectResponse{
			ID:           project.ID,
			Name:         project.Name,
			Description:  project.Description,
			Organization: project.Organization,
			Owner:        project.Owner,
			Code:         project.Code,
			CreatedAt:    project.CreatedAt,
		},
	}
}
