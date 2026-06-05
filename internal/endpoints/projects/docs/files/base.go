package files

import (
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
)

func toFileResponse(f db.DocFile) schemas.FileResponse {
	return schemas.FileResponse{
		ID:          f.ID,
		DirectoryID: f.Directory,
		Name:        f.Name,
		Content:     f.Content,
		CreatedBy:   f.CreatedBy,
		CreatedAt:   f.CreatedAt,
		UpdatedAt:   f.UpdatedAt,
	}
}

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
