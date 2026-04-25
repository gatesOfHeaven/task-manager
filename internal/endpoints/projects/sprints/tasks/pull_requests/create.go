package pull_requests

import (
	"errors"
	"fmt"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type CreateTaskPullRequestEndpoint struct{}

func (CreateTaskPullRequestEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests"
}
func (CreateTaskPullRequestEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateTaskPullRequestEndpoint) GetSummary() string { return "Create a pull request for a sprint task" }

func (CreateTaskPullRequestEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateTaskPullRequestBody, pkg.None],
) httplib.Response[pkg.None] {
	task := httplib.Resolve[db.Task](req.Ctx)
	me := httplib.Resolve[db.User](req.Ctx)
	project := httplib.Resolve[db.Project](req.Ctx)

	repoID, err := dblib.ParseUUID(req.Body.RepositoryID)
	if err != nil {
		return httplib.ErrBadRequest[pkg.None]("invalid repositoryId")
	}

	repository, err := dblib.Queries().GetRepositoryByID(req.Ctx, db.GetRepositoryByIDParams{
		ID:      repoID,
		Project: project.ID,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[pkg.None]("Repository not found")
		}
		return httplib.ErrInternal[pkg.None](err)
	}

	if repository.GithostType != db.GithostTypeGitlab {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusNotImplemented,
			Message:    httplib.ResponseMessage{Code: "not-implemented", Text: "Pull request creation is only supported for GitLab repositories"},
		}
	}

	var s gitlab.GitLabService
	isOAuth := !repository.SecretKey.Valid

	if isOAuth {
		account, err := dblib.Queries().GetOAuthAccountByUserAndProvider(req.Ctx, db.GetOAuthAccountByUserAndProviderParams{
			UserID:   me.ID,
			Provider: "gitlab",
		})
		if err != nil {
			if dblib.NoRowsErr(err) {
				return httplib.ErrUnauthorized[pkg.None]("gitlab-not-connected")
			}
			return httplib.ErrInternal[pkg.None](err)
		}
		s = gitlab.GitLabService{
			BaseUrl:    repository.GithostUrl,
			OAuthToken: account.AccessToken,
			RepoId:     repository.InternalID,
		}
	} else {
		s = gitlab.GitLabService{
			BaseUrl:      repository.GithostUrl,
			PrivateToken: repository.SecretKey.String,
			RepoId:       repository.InternalID,
		}
	}

	taskCode := fmt.Sprintf("%s-%d", project.Code, task.TaskNumber.Int32)
	displayName := fmt.Sprintf("%s implementation", taskCode)

	_, err = dblib.Transaction(req.Ctx, "Create Pull Request", func(q *db.Queries) (pgtype.UUID, error) {
		prID, err := q.CreatePullRequestReturning(req.Ctx, db.CreatePullRequestReturningParams{
			Task:             task.ID,
			Repository:       repository.ID,
			ExternalPrNumber: 0,
			Author:           me.ID,
			Name:             displayName,
			State:            "opened",
			Branch:           req.Body.Branch,
		})
		if err != nil {
			return prID, err
		}

		gitlabTitle := fmt.Sprintf("[%s] %s", prID.String(), displayName)
		description := fmt.Sprintf(
			"Source branch: `%s`\nTarget branch: `%s`\nTask: %s",
			req.Body.Branch, repository.DefaultBranch.String, taskCode,
		)

		mr, err := s.CreateMergeRequest(req.Body.Branch, repository.DefaultBranch.String, gitlabTitle, description)
		if err != nil {
			return prID, err
		}

		return prID, q.UpdatePullRequestMeta(req.Ctx, db.UpdatePullRequestMetaParams{
			ID:               prID,
			ExternalPrNumber: mr.IID,
			Name:             displayName,
			State:            mr.State,
		})
	})
	if err != nil {
		if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
			return httplib.ErrForbidden[pkg.None](err.Error())
		}
		if errors.As(err, &gitlab.ProjectNotFoundError{}) {
			return httplib.ErrNotFound[pkg.None](err.Error())
		}
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Pull request created"},
	}
}
