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

	"github.com/jackc/pgx/v5/pgtype"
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
	projectID := httplib.Resolve[db.Project](req.Ctx).ID

	switch req.Body.AuthType {
	case "pat":
		return createWithPAT(req, projectID)
	case "oauth":
		return createWithOAuth(req, projectID)
	default:
		return httplib.ErrBadRequest[schemas.RepositoryResponse]("authType must be 'oauth' or 'pat'")
	}
}

func createWithPAT(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateRepositoryBody, pkg.None],
	projectID pgtype.UUID,
) httplib.Response[schemas.RepositoryResponse] {
	if req.Body.GitHostURL == "" {
		return httplib.ErrBadRequest[schemas.RepositoryResponse]("gitHostUrl is required for pat auth")
	}
	if req.Body.SecretKey == "" {
		return httplib.ErrBadRequest[schemas.RepositoryResponse]("secretKey is required for pat auth")
	}
	if req.Body.ExpirationDate == "" {
		return httplib.ErrBadRequest[schemas.RepositoryResponse]("expirationDate is required for pat auth")
	}

	secretExpiresAt, err := dblib.ParseUTCTimestampToLocal(req.Body.ExpirationDate)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.RepositoryResponse]("Invalid expiration date")
	}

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
			SecretKey:       pgtype.Text{String: s.PrivateToken, Valid: true},
			SecretExpiresAt: secretExpiresAt,
			DefaultBranch:   dblib.NullText(repoInfo.DefaultBranch),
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

func createWithOAuth(
	req httplib.Request[pkg.None, pkg.None, schemas.CreateRepositoryBody, pkg.None],
	projectID pgtype.UUID,
) httplib.Response[schemas.RepositoryResponse] {
	if req.Body.GitLabProjectID == 0 {
		return httplib.ErrBadRequest[schemas.RepositoryResponse]("gitlabProjectId is required for oauth auth")
	}

	me := httplib.Resolve[db.User](req.Ctx)
	account, err := dblib.Queries().GetOAuthAccountByUserAndProvider(req.Ctx, db.GetOAuthAccountByUserAndProviderParams{
		UserID:   me.ID,
		Provider: "gitlab",
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrUnauthorized[schemas.RepositoryResponse]("gitlab-not-connected")
		}
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	gitHostURL := "https://gitlab.com"
	if req.Body.GitHostURL != "" {
		gitHostURL = strings.Trim(strings.TrimSpace(req.Body.GitHostURL), "/")
	}

	s := gitlab.GitLabService{
		BaseUrl:    gitHostURL,
		OAuthToken: account.AccessToken,
	}
	repoInfo, err := s.FetchRepoInfoByID(req.Body.GitLabProjectID)
	if err != nil {
		if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
			return httplib.ErrUnauthorized[schemas.RepositoryResponse]("gitlab-token-invalid")
		}
		if errors.As(err, &gitlab.ProjectNotFoundError{}) {
			return httplib.ErrNotFound[schemas.RepositoryResponse](err.Error())
		}
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	existingRepos, err := dblib.Queries().ListRepositoriesByProject(req.Ctx, projectID)
	if err == nil && slices.ContainsFunc(existingRepos, func(repo db.Repository) bool {
		gitHostMatch := repo.GithostType == db.GithostTypeGitlab
		return gitHostMatch && (repo.InternalID == repoInfo.ID || repo.Name == repoInfo.NameWithNamespace)
	}) {
		return httplib.ErrConflict[schemas.RepositoryResponse]("Repository already connected to this project")
	}

	repository, err := dblib.Queries().CreateRepository(req.Ctx, db.CreateRepositoryParams{
		Project:         projectID,
		GithostType:     db.GithostTypeGitlab,
		GithostUrl:      s.BaseUrl,
		InternalID:      repoInfo.ID,
		Name:            repoInfo.NameWithNamespace,
		SecretKey:       pgtype.Text{Valid: false},
		SecretExpiresAt: pgtype.Timestamptz{Valid: false},
		DefaultBranch:   dblib.NullText(repoInfo.DefaultBranch),
	})
	if err != nil {
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	return httplib.Response[schemas.RepositoryResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Repository created"},
		Data:       toRepositoryResponse(repository),
	}
}
