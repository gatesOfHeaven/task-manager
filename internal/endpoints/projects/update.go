package projects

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

type UpdateProjectEndpoint struct{}

func (UpdateProjectEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects/{projectId}" }
func (UpdateProjectEndpoint) GetMethod() string  { return "PATCH" }
func (UpdateProjectEndpoint) GetSummary() string { return "Update a project" }

func (UpdateProjectEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, schemas.UpdateProjectBody, pkg.None],
) httplib.Response[schemas.ProjectResponse] {
	ctx := context.Background()
	q := req.Db()

	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Project not found"}}
	}

	existing, err := q.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Project not found"}}
		}
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	name := existing.Name
	if req.Body.Name != "" {
		name = req.Body.Name
	}
	description := existing.Description
	if req.Body.Description != "" {
		description = conv.NullText(req.Body.Description)
	}

	project, err := q.UpdateProject(ctx, db.UpdateProjectParams{
		ID:          projectID,
		Name:        name,
		Description: description,
	})
	if err != nil {
		return httplib.Response[schemas.ProjectResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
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
			CreatedAt:    project.CreatedAt,
		},
	}
}
