package repositories

import (
	"task-manager/internal/db"
	"task-manager/internal/integrations"
	"task-manager/internal/resources/schemas"
)

func toRepositoryResponse(repo db.Repository) schemas.RepositoryResponse {
	return schemas.RepositoryResponse{
		ID:              repo.ID,
		Name:            repo.Name,
		URL:             integrations.RepositoryURL(repo),
		Project:         repo.Project,
		GitHostType:     repo.GithostType,
		GitHostURL:      repo.GithostUrl,
		InternalID:      repo.InternalID,
		IsActive:        integrations.IsRepositoryActive(repo),
		SecretExpiresAt: repo.SecretExpiresAt,
		CreatedAt:       repo.CreatedAt,
		UpdatedAt:       repo.UpdatedAt,
	}
}
