package snapshots

import (
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
)

func toSnapshotResponse(s db.DocFileSnapshot) schemas.SnapshotResponse {
	return schemas.SnapshotResponse{
		ID:         s.ID,
		FileID:     s.File,
		Content:    s.Content,
		EditorID:   s.EditorID,
		EditorType: string(s.EditorType),
		CreatedAt:  s.CreatedAt,
	}
}
