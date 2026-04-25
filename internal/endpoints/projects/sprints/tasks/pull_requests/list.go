package pull_requests

import (
	"net/http"
	"regexp"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListTaskPullRequestsEndpoint struct{}

func (ListTaskPullRequestsEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests"
}
func (ListTaskPullRequestsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListTaskPullRequestsEndpoint) GetSummary() string { return "List pull requests for a sprint task" }

var prTitlePrefixPattern = regexp.MustCompile(`^\[[0-9a-f-]{36}\]\s*`)

func stripPRTitlePrefix(name string) string {
	return prTitlePrefixPattern.ReplaceAllString(name, "")
}

func (ListTaskPullRequestsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskPullRequestResponse] {
	task := httplib.Resolve[db.Task](req.Ctx)

	rows, err := dblib.Queries().ListTaskPullRequests(req.Ctx, task.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.TaskPullRequestResponse](err)
	}

	response := make([]schemas.TaskPullRequestResponse, 0, len(rows))
	for _, row := range rows {
		response = append(response, schemas.TaskPullRequestResponse{
			ID:                   row.ID,
			Repository:           row.Repository,
			ExternalPrNumber:     row.ExternalPrNumber,
			Name:                 stripPRTitlePrefix(row.Name),
			State:                row.State,
			Branch:               row.Branch,
			CreatedAt:            row.CreatedAt,
			GithostUrl:           row.GithostUrl,
			RepositoryInternalID: row.RepositoryInternalID,
		})
	}

	return httplib.Response[[]schemas.TaskPullRequestResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Pull requests retrieved"},
		Data:       response,
	}
}
