package repositories

import (
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
)

func toRepositoryResponse(repository db.Repository) schemas.RepositoryResponse {
	return schemas.RepositoryResponse{
		ID:              repository.ID,
		Project:         repository.Project,
		GitHostType:     repository.GithostType,
		GitHostURL:      repository.GithostUrl,
		InternalID:      repository.InternalID,
		SecretKey:       repository.SecretKey,
		SecretExpiresAt: repository.SecretExpiresAt,
		CreatedAt:       repository.CreatedAt,
		UpdatedAt:       repository.UpdatedAt,
	}
}
