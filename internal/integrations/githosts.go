package integrations

import (
	"fmt"
	"task-manager/internal/db"
	"time"
)

func RepositoryURL(repo db.Repository) string {
	switch repo.GithostType {
	case db.GithostTypeGitlab:
		return fmt.Sprintf("%s/projects/%d", repo.GithostUrl, repo.InternalID)
	default:
		return ""
	}
}

func IsRepositoryActive(repo db.Repository) bool {
	return repo.SecretExpiresAt.Time.After(time.Now())
}