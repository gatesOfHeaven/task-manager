package schemas

import "github.com/jackc/pgx/v5/pgtype"

// ── Path params ───────────────────────────────────────────────────────────────

type TaskPathParams struct {
	TaskID string `path:"taskId" validate:"required"`
}

type TaskAssigneePathParams struct {
	TaskID string `path:"taskId" validate:"required"`
	UserID string `path:"userId" validate:"required"`
}

type TaskTagPathParams struct {
	TaskID string `path:"taskId" validate:"required"`
	TagID  string `path:"tagId"  validate:"required"`
}

// ── Request bodies ────────────────────────────────────────────────────────────

type CreateTaskBody struct {
	Title       string `json:"title"       validate:"required"`
	StatusID    string `json:"status_id"   validate:"required"`
	SprintID    string `json:"sprint_id"`
	ParentID    string `json:"parent_id"`
	Description string `json:"description"`
}

type CreateSprintTaskBody struct {
	Title       string `json:"title"       validate:"required"`
	StatusID    string `json:"status_id"   validate:"required"`
	ParentID    string `json:"parent_id"`
	Description string `json:"description"`
}

type UpdateTaskBody struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	StatusID    string `json:"status_id"`
	SprintID    string `json:"sprint_id"`
	PrID        string `json:"pr_id"`
}

type UpdateSprintTaskBody struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	StatusID    string `json:"status_id"`
}

type PatchTaskStatusBody struct {
	StatusID string `json:"status_id" validate:"required"`
}

type AssignTaskBody struct {
	UserID string `json:"user_id" validate:"required"`
}

type AddTaskTagBody struct {
	TagID string `json:"tag_id" validate:"required"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type TaskResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Sprint      pgtype.UUID        `json:"sprint"`
	Parent      pgtype.UUID        `json:"parent"`
	CreatedBy   pgtype.UUID        `json:"created_by"`
	Title       string             `json:"title"`
	Status      pgtype.UUID        `json:"status"`
	Description pgtype.Text        `json:"description"`
	Pr          pgtype.UUID        `json:"pr"`
	CreatedAt   pgtype.Timestamptz `json:"created_at"`
	UpdatedAt   pgtype.Timestamptz `json:"updated_at"`
}

type TaskAssigneeResponse struct {
	ID    pgtype.UUID `json:"id"`
	Name  string      `json:"name"`
	Email string      `json:"email"`
}

type TaskTagResponse struct {
	ID    pgtype.UUID `json:"id"`
	Name  string      `json:"name"`
	Color string      `json:"color"`
}
