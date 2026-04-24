package repositories

import (
	"net/http"
	"slices"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UpdateRepositoryEndpoint struct{}

func (UpdateRepositoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}"
}
func (UpdateRepositoryEndpoint) GetMethod() string  { return http.MethodPatch }
func (UpdateRepositoryEndpoint) GetSummary() string { return "Update a repository" }

func (UpdateRepositoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.UpdateRepositoryBody, pkg.None],
) httplib.Response[schemas.RepositoryResponse] {
	existing := httplib.Resolve[db.Repository](req.Ctx)

	secretKey := existing.SecretKey
	if req.Body.SecretKey != "" {
		secretKey = dblib.NullText(req.Body.SecretKey)
	}

	secretExpiresAt := existing.SecretExpiresAt
	if req.Body.ExpirationDate != "" {
		parsedSecretExpiresAt, err := dblib.ParseUTCTimestampToLocal(req.Body.ExpirationDate)
		if err != nil {
			return httplib.ErrUnprocessable[schemas.RepositoryResponse]("Invalid expiration date")
		}
		secretExpiresAt = parsedSecretExpiresAt
	}

	projectID := httplib.Resolve[db.Project](req.Ctx).ID
	existingRepos, err := dblib.Queries().ListRepositoriesByProject(req.Ctx, projectID)
	if err == nil && slices.ContainsFunc(existingRepos, func(repo db.Repository) bool {
		gitHostMatch := repo.GithostType == existing.GithostType
		isDifferentRepo := repo.ID != existing.ID
		return isDifferentRepo && gitHostMatch && (repo.InternalID == existing.InternalID || repo.Name == existing.Name)
	}) {
		return httplib.ErrConflict[schemas.RepositoryResponse]("Repository already connected to this project")
	}

	repository, err := dblib.Queries().UpdateRepository(req.Ctx, db.UpdateRepositoryParams{
		ID:              existing.ID,
		GithostType:     existing.GithostType,
		GithostUrl:      existing.GithostUrl,
		InternalID:      existing.InternalID,
		SecretKey:       secretKey,
		SecretExpiresAt: secretExpiresAt,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	return httplib.Response[schemas.RepositoryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Repository updated"},
		Data:       toRepositoryResponse(repository),
	}
}
