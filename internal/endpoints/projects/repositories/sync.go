package repositories

import (
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type SyncRepositoryEndpoint struct{}

func (SyncRepositoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/sync"
}
func (SyncRepositoryEndpoint) GetMethod() string  { return http.MethodPost }
func (SyncRepositoryEndpoint) GetSummary() string { return "Sync repository info from git host" }

func (SyncRepositoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.RepositoryResponse] {
	existing := httplib.Resolve[db.Repository](req.Ctx)

	if existing.GithostType != db.GithostTypeGitlab {
		return httplib.Response[schemas.RepositoryResponse]{
			StatusCode: http.StatusNotImplemented,
			Message:    httplib.ResponseMessage{Code: "not-implemented", Text: "Sync is only supported for GitLab repositories"},
			Data:       pkg.Zero[schemas.RepositoryResponse](),
		}
	}

	params := db.UpdateRepositoryParams{
		ID:              existing.ID,
		GithostType:     existing.GithostType,
		GithostUrl:      existing.GithostUrl,
		InternalID:      existing.InternalID,
		Name:            existing.Name,
		SecretKey:       existing.SecretKey,
		SecretExpiresAt: existing.SecretExpiresAt,
		DefaultBranch:   existing.DefaultBranch,
	}

	var s gitlab.GitLabService
	isOAuth := !existing.SecretKey.Valid

	if isOAuth {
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
		s = gitlab.GitLabService{
			BaseUrl:    existing.GithostUrl,
			OAuthToken: account.AccessToken,
			RepoId:     existing.InternalID,
		}
	} else {
		s = gitlab.GitLabService{
			BaseUrl:      existing.GithostUrl,
			PrivateToken: existing.SecretKey.String,
			RepoId:       existing.InternalID,
		}
	}

	repoInfo, err := s.FetchRepoInfoByID(existing.InternalID)
	if err != nil {
		if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
			if !isOAuth {
				params.SecretExpiresAt = pgtype.Timestamptz{Time: time.Unix(0, 0), Valid: true}
				_, _ = dblib.Queries().UpdateRepository(req.Ctx, params)
			}
			return httplib.ErrForbidden[schemas.RepositoryResponse](err.Error())
		}
		if errors.As(err, &gitlab.ProjectNotFoundError{}) {
			return httplib.ErrNotFound[schemas.RepositoryResponse](err.Error())
		}
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	params.Name = repoInfo.NameWithNamespace
	params.DefaultBranch = dblib.NullText(repoInfo.DefaultBranch)
	repository, err := dblib.Queries().UpdateRepository(req.Ctx, params)
	if err != nil {
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	return httplib.Response[schemas.RepositoryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Repository synced"},
		Data:       toRepositoryResponse(repository),
	}
}
