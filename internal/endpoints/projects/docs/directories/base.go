package directories

import (
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"

	"github.com/jackc/pgx/v5/pgtype"
)

func toDirectoryResponse(d db.DocDirectory) schemas.DirectoryResponse {
	return schemas.DirectoryResponse{
		ID:        d.ID,
		ProjectID: d.Project,
		ParentID:  d.Parent,
		Name:      d.Name,
		CreatedBy: d.CreatedBy,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func buildTree(root db.DocDirectory, all []db.DocDirectory) schemas.DirectoryTreeResponse {
	node := schemas.DirectoryTreeResponse{
		DirectoryResponse: toDirectoryResponse(root),
		Children:          []schemas.DirectoryTreeResponse{},
	}
	for _, d := range all {
		if d.Parent == (pgtype.UUID{Valid: true, Bytes: root.ID.Bytes}) {
			node.Children = append(node.Children, buildTree(d, all))
		}
	}
	return node
}
