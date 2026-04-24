package repositories

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"task-manager/internal/db"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreateRepositoryEndpoint struct{}

func (CreateRepositoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories"
}
func (CreateRepositoryEndpoint) GetMethod() string  { return http.MethodPost }
func (CreateRepositoryEndpoint) GetSummary() string { return "Create a project repository" }

func (CreateRepositoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateRepositoryBody, pkg.None],
) httplib.Response[schemas.RepositoryResponse] {
	secretExpiresAt, err := dblib.ParseUTCTimestampToLocal(req.Body.ExpirationDate)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.RepositoryResponse]("Invalid expiration date")
	}

	projectID := httplib.Resolve[db.Project](req.Ctx).ID
	s := gitlab.GitLabService{
		BaseUrl:      strings.Trim(strings.TrimSpace(req.Body.GitHostURL), "/"),
		PrivateToken: strings.TrimSpace(req.Body.SecretKey),
	}
	repoInfo, err := s.FetchRepoInfo()
	if err != nil {
		if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
			return httplib.ErrBadRequest[schemas.RepositoryResponse](err.Error())
		}
		if errors.As(err, &gitlab.ProjectNotFoundError{}) {
			return httplib.ErrNotFound[schemas.RepositoryResponse](err.Error())
		}
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	existingRepos, err := dblib.Queries().ListRepositoriesByProject(req.Ctx, projectID)
	if err == nil && slices.ContainsFunc(existingRepos, func(repo db.Repository) bool {
		gitHostMatch := repo.GithostType == db.GithostType(req.Body.GitHostType)
		return gitHostMatch && (repo.InternalID == repoInfo.ID || repo.Name == repoInfo.NameWithNamespace)
	}) {
		return httplib.ErrConflict[schemas.RepositoryResponse]("Repository already connected to this project")
	}

	repository, err := dblib.Transaction(req.Ctx, "Create Repository", func(q *db.Queries) (db.Repository, error) {
		repository, err := q.CreateRepository(req.Ctx, db.CreateRepositoryParams{
			Project:         projectID,
			GithostType:     db.GithostType(req.Body.GitHostType),
			GithostUrl:      s.BaseUrl,
			InternalID:      repoInfo.ID,
			Name:            repoInfo.NameWithNamespace,
			SecretKey:       s.PrivateToken,
			SecretExpiresAt: secretExpiresAt,
		})
		if err != nil {
			return repository, err
		}
		if err := s.BindWebhooks(repoInfo); err != nil {
			return repository, err
		}
		return repository, nil
	})
	if err != nil {
		if errors.As(err, &gitlab.AccessDeniedError{}) {
			return httplib.ErrForbidden[schemas.RepositoryResponse](err.Error())
		}
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	return httplib.Response[schemas.RepositoryResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Repository created"},
		Data:       toRepositoryResponse(repository),
	}
}
