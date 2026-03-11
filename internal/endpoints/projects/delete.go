package projects

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type DeleteProjectEndpoint struct{}

func (DeleteProjectEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects/{projectId}" }
func (DeleteProjectEndpoint) GetMethod() string  { return "DELETE" }
func (DeleteProjectEndpoint) GetSummary() string { return "Soft-delete a project" }

func (DeleteProjectEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.ErrNotFound("Project not found")
	}

	if _, err := req.Db().DeleteProject(context.Background(), projectID); err != nil {
		return httplib.ErrInternal()
	}

	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
