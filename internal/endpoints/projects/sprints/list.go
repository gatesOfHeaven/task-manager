package sprints

import (
	"net/http"

	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type listSprintsPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
}

type listSprintsQueryParams struct {
	Active string `query:"active"`
}

type ListSprintsEndpoint struct{}

func (ListSprintsEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints"
}
func (ListSprintsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListSprintsEndpoint) GetSummary() string { return "List sprints in a project" }

func (ListSprintsEndpoint) Handle(
	req httplib.Request[listSprintsPathParams, listSprintsQueryParams, pkg.None, pkg.None],
) httplib.Response[[]schemas.SprintResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	q := dblib.Queries()

	var sprints []db.Sprint
	var err error

	if req.QueryParams.Active == "true" {
		sprints, err = q.ListActiveSprintsByProject(req.Ctx, project.ID)
	} else {
		sprints, err = q.ListSprintsByProject(req.Ctx, project.ID)
	}
	if err != nil {
		return httplib.ErrInternal[[]schemas.SprintResponse](err)
	}

	response := make([]schemas.SprintResponse, len(sprints))
	for i, s := range sprints {
		response[i] = sprintToResponse(s)
	}

	return httplib.Response[[]schemas.SprintResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Sprints retrieved"},
		Data:       response,
	}
}
