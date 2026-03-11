package projects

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

type GetProjectEndpoint struct{}

func (GetProjectEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects/{projectId}" }
func (GetProjectEndpoint) GetMethod() string  { return "GET" }
func (GetProjectEndpoint) GetSummary() string { return "Get a project by ID" }

func (GetProjectEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectResponse] {
	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Project not found"}}
	}

	project, err := req.Db().GetProjectByID(context.Background(), projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Project not found"}}
		}
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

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
