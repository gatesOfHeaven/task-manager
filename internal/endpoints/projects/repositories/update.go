package repositories

import (
	"net/http"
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

	gitHostType := existing.GithostType
	if req.Body.GitHostType != "" {
		gitHostType = db.GithostType(req.Body.GitHostType)
	}

	gitHostURL := existing.GithostUrl
	if req.Body.GitHostURL != "" {
		gitHostURL = req.Body.GitHostURL
	}

	internalID := existing.InternalID
	if req.Body.InternalID != "" {
		internalID = req.Body.InternalID
	}

	permissions := existing.Permissions
	if len(req.Body.Permissions) > 0 {
		permissions = parseRepositoryPermissions(req.Body.Permissions)
	}

	secretKey := existing.SecretKey
	if req.Body.SecretKey != "" {
		secretKey = req.Body.SecretKey
	}

	secretExpiresAt := existing.SecretExpiresAt
	if req.Body.SecretExpiresAt != "" {
		parsedSecretExpiresAt, err := dblib.ParseTimestamp(req.Body.SecretExpiresAt)
		if err != nil {
			return httplib.ErrUnprocessable[schemas.RepositoryResponse]("Invalid secret expiration datetime")
		}
		secretExpiresAt = parsedSecretExpiresAt
	}

	repository, err := dblib.Queries().UpdateRepository(req.Ctx, db.UpdateRepositoryParams{
		ID:              existing.ID,
		GithostType:     gitHostType,
		GithostUrl:      gitHostURL,
		InternalID:      internalID,
		Permissions:     permissions,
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
