package tags

import (
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
)

func tagResponse(t db.Tag) schemas.TagResponse {
	return schemas.TagResponse{
		ID:             t.ID,
		OrganizationID: t.OrganizationID,
		UserID:         t.UserID,
		Name:           t.Name,
		Color:          t.Color,
		CreatedAt:      t.CreatedAt,
	}
}
