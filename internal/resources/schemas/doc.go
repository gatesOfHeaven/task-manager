package schemas

import "github.com/jackc/pgx/v5/pgtype"

// ── Directory request bodies ──────────────────────────────────────────────────

type CreateDirectoryBody struct {
	Name     string  `json:"name"     validate:"required,min=1,max=255"`
	ParentID *string `json:"parentId" validate:"omitempty,uuid"`
}

type UpdateDirectoryBody struct {
	Name     *string `json:"name"     validate:"omitempty,min=1,max=255"`
	ParentID *string `json:"parentId" validate:"omitempty,uuid"`
}

// ── File request bodies ───────────────────────────────────────────────────────

type CreateFileBody struct {
	Name    string `json:"name"    validate:"required,min=1,max=255"`
	Content string `json:"content"`
}

type UpdateFileBody struct {
	Name    *string `json:"name"    validate:"omitempty,min=1,max=255"`
	Content *string `json:"content"`
}

// ── Path params ───────────────────────────────────────────────────────────────

type DocDirectoryPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	DirID     string `path:"dirId"     validate:"required,uuid"`
}

type DocFilePathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	FileID    string `path:"fileId"    validate:"required,uuid"`
}

type DocSnapshotPathParams struct {
	OrgID      string `path:"orgId"       validate:"required,uuid"`
	ProjectID  string `path:"projectId"   validate:"required,uuid"`
	FileID     string `path:"fileId"      validate:"required,uuid"`
	SnapshotID string `path:"snapshotId"  validate:"required,uuid"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type DirectoryResponse struct {
	ID        pgtype.UUID        `json:"id"`
	ProjectID pgtype.UUID        `json:"projectId"`
	ParentID  pgtype.UUID        `json:"parentId"`
	Name      string             `json:"name"`
	CreatedBy pgtype.UUID        `json:"createdBy"`
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	UpdatedAt pgtype.Timestamptz `json:"updatedAt"`
}

type DirectoryTreeResponse struct {
	DirectoryResponse
	Children []DirectoryTreeResponse `json:"children"`
}

type FileResponse struct {
	ID          pgtype.UUID        `json:"id"`
	DirectoryID pgtype.UUID        `json:"directoryId"`
	Name        string             `json:"name"`
	Content     string             `json:"content"`
	CreatedBy   pgtype.UUID        `json:"createdBy"`
	CreatedAt   pgtype.Timestamptz `json:"createdAt"`
	UpdatedAt   pgtype.Timestamptz `json:"updatedAt"`
}

type SnapshotResponse struct {
	ID         pgtype.UUID        `json:"id"`
	FileID     pgtype.UUID        `json:"fileId"`
	Content    string             `json:"content"`
	EditorID   pgtype.UUID        `json:"editorId"`
	EditorType string             `json:"editorType"`
	CreatedAt  pgtype.Timestamptz `json:"createdAt"`
}
