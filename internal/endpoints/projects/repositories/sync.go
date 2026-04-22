package repositories

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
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

	s := gitlab.GitLabService{
		BaseUrl:      existing.GithostUrl,
		PrivateToken: existing.SecretKey,
		RepoId:       existing.InternalID,
	}

	repoInfo, err := s.FetchRepoInfoByID(existing.InternalID)
	if err != nil {
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	repository, err := dblib.Queries().UpdateRepository(req.Ctx, db.UpdateRepositoryParams{
		ID:              existing.ID,
		GithostType:     existing.GithostType,
		GithostUrl:      existing.GithostUrl,
		InternalID:      existing.InternalID,
		Name:            repoInfo.NameWithNamespace,
		SecretKey:       existing.SecretKey,
		SecretExpiresAt: existing.SecretExpiresAt,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	return httplib.Response[schemas.RepositoryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Repository synced"},
		Data:       toRepositoryResponse(repository),
	}
}
