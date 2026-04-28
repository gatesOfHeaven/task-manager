package schemas

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TruncateDesc(t pgtype.Text) string {
	r := []rune(t.String)
	if len(r) > 25 {
		return string(r[:25])
	}
	return t.String
}

// ── Assignee ──────────────────────────────────────────────────────────────────

type TaskUserResponse struct {
	ID   pgtype.UUID `json:"id"`
	Name string      `json:"name"`
}

// ── Sprint task schemas ───────────────────────────────────────────────────────

type CreateSprintTaskBody struct {
	Title       string   `json:"title"       validate:"required"`
	StatusID    string   `json:"statusId"    validate:"required,uuid"`
	Description string   `json:"description"`
	ParentID    string   `json:"parentId"    validate:"omitempty,uuid"`
	TagID       string   `json:"tagId"       validate:"omitempty,uuid"`
	StartDate   string   `json:"startDate"   validate:"omitempty"`
	EndDate     string   `json:"endDate"     validate:"omitempty"`
	AssigneeIDs []string `json:"assigneeIds"`
}

type SprintTaskPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	SprintID  string `path:"sprintId"  validate:"required,uuid"`
	TaskID    string `path:"taskId"    validate:"required,uuid"`
}

type UpdateSprintTaskBody struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	StatusID    string   `json:"statusId"    validate:"omitempty,uuid"`
	TagID       string   `json:"tagId"       validate:"omitempty,uuid"`
	StartDate   string   `json:"startDate"   validate:"omitempty"`
	EndDate     string   `json:"endDate"     validate:"omitempty"`
	AssigneeIDs []string `json:"assigneeIds"`
}

// ── Personal task schemas ─────────────────────────────────────────────────────

type CreatePersonalTaskBody struct {
	Title       string   `json:"title"       validate:"required"`
	StatusID    string   `json:"statusId"    validate:"required,uuid"`
	Description string   `json:"description"`
	ParentID    string   `json:"parentId"    validate:"omitempty,uuid"`
	TagID       string   `json:"tagId"       validate:"omitempty,uuid"`
	StartDate   string   `json:"startDate"   validate:"omitempty"`
	EndDate     string   `json:"endDate"     validate:"omitempty"`
	AssigneeIDs []string `json:"assigneeIds"`
}

type UpdatePersonalTaskBody struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	StatusID    string   `json:"statusId"    validate:"omitempty,uuid"`
	TagID       string   `json:"tagId"       validate:"omitempty,uuid"`
	StartDate   string   `json:"startDate"   validate:"omitempty"`
	EndDate     string   `json:"endDate"     validate:"omitempty"`
	AssigneeIDs []string `json:"assigneeIds"`
}

type PersonalTaskPathParams struct {
	TaskID string `path:"taskId" validate:"required,uuid"`
}

// ── Attachment schemas ────────────────────────────────────────────────────────

type PresignAttachmentBody struct {
	Filename    string `json:"filename"    validate:"required"`
	ContentType string `json:"contentType" validate:"required"`
	FileSize    int64  `json:"fileSize"    validate:"required,min=1,max=15728640"`
}

type AttachmentFilePathParams struct {
	TaskID string `path:"taskId"  validate:"required,uuid"`
	FileID string `path:"fileId"  validate:"required,uuid"`
}

type AttachmentResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Filename    string             `json:"filename"`
	ContentType string             `json:"contentType"`
	FileSize    int64              `json:"fileSize"`
	CreatedAt   pgtype.Timestamptz `json:"createdAt"`
	URL         string             `json:"url"`
}

type PresignResponse struct {
	FileID    pgtype.UUID `json:"fileId"`
	UploadURL string      `json:"uploadUrl"`
}

// ── Response bodies ───────────────────────────────────────────────────────────

type TaskResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Sprint      pgtype.UUID        `json:"sprint"`
	ShortId     string             `json:"shortId"`
	Title       string             `json:"title"`
	Status      pgtype.UUID        `json:"status"`
	Description string             `json:"description"`
	CreatedBy   pgtype.UUID        `json:"createdBy"`
	TagID       pgtype.UUID        `json:"tagId"`
	Assignees   []TaskUserResponse `json:"assignees"`
}

type TaskDetailResponse struct {
	ID          pgtype.UUID        `json:"id"`
	Sprint      pgtype.UUID        `json:"sprint"`
	ShortId     string             `json:"shortId"`
	Parent      pgtype.UUID        `json:"parent"`
	Title       string             `json:"title"`
	Status      pgtype.UUID        `json:"status"`
	Description string             `json:"description"`
	CreatedBy   pgtype.UUID        `json:"createdBy"`
	TagID       pgtype.UUID        `json:"tagId"`
	StartDate   pgtype.Date        `json:"startDate"`
	EndDate     pgtype.Date        `json:"endDate"`
	CreatedAt   pgtype.Timestamptz `json:"createdAt"`
	UpdatedAt   pgtype.Timestamptz `json:"updatedAt"`
	Author      TaskUserResponse   `json:"author"`
	Assignees   []TaskUserResponse `json:"assignees"`
}

type UpdateSprintTaskStatusBody struct {
	StatusID string `json:"statusId" validate:"required,uuid"`
}

// ── Pull request schemas ──────────────────────────────────────────────────────

type CreateTaskPullRequestBody struct {
	RepositoryID string `json:"repositoryId"   validate:"required,uuid"`
	SourceBranch string `json:"sourceBranch"   validate:"required"`
}

type TaskPullRequestResponse struct {
	ID               pgtype.UUID        `json:"id"`
	Repository       pgtype.UUID        `json:"repository"`
	ExternalPrNumber int32              `json:"externalPrNumber"`
	Name             string             `json:"name"`
	State            string             `json:"state"`
	SourceBranch     string             `json:"sourceBranch"`
	TargetBranch     string             `json:"targetBranch"`
	CreatedAt        pgtype.Timestamptz `json:"createdAt"`
	GithostUrl       string             `json:"githostUrl"`
	RepositoryInternalID int32          `json:"repositoryInternalId"`
}

// ── Comment schemas ───────────────────────────────────────────────────────────

type CreateTaskCommentBody struct {
	Content string `json:"content" validate:"required,max=5000"`
}

// ── Task event response schemas ───────────────────────────────────────────────

type TaskEventUserResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TaskEventCommentChangeResponse struct {
	ID        string    `json:"id"`
	Field     string    `json:"field"`
	OldValue  string    `json:"oldValue"`
	NewValue  string    `json:"newValue"`
	CreatedAt time.Time `json:"createdAt"`
}

type TaskEventCommentResponse struct {
	ID        string                           `json:"id"`
	Content   *string                          `json:"content"`
	User      *TaskEventUserResponse           `json:"user"`
	Changes   []TaskEventCommentChangeResponse `json:"changes"`
	CreatedAt time.Time                        `json:"createdAt"`
}

type TaskEventGitPushResponse struct {
	Repository        string  `json:"repository"`
	LastCommit        string  `json:"lastCommit"`
	LastCommitMessage string  `json:"lastCommitMessage"`
	TotalCommitsCount int32   `json:"totalCommitsCount"`
	Branch            string  `json:"branch"`
	GitUserName       string  `json:"gitUserName"`
	GitUserUsername   string  `json:"gitUserUsername"`
	GitUserEmail      *string `json:"gitUserEmail"`
	GitUserAvatarUrl  string  `json:"gitUserAvatarUrl"`
}

type TaskEventPRResponse struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	State            string                 `json:"state"`
	SourceBranch     string                 `json:"sourceBranch"`
	TargetBranch     string                 `json:"targetBranch"`
	ExternalPrNumber int32                  `json:"externalPrNumber"`
	Author           *TaskEventUserResponse `json:"author"`
}

type TaskEventPRReviewResponse struct {
	State   string                 `json:"state"`
	Summary string                 `json:"summary"`
	Author  *TaskEventUserResponse `json:"author"`
}

type TaskEventPRFinishResponse struct {
	State     string                 `json:"state"`
	Initiator *TaskEventUserResponse `json:"initiator"`
}

type TaskEventResponse struct {
	ID        string                      `json:"id"`
	Type      string                      `json:"type"`
	CreatedAt time.Time                   `json:"createdAt"`
	Comment   *TaskEventCommentResponse   `json:"comment"`
	GitPush   *TaskEventGitPushResponse   `json:"gitPush"`
	PR        *TaskEventPRResponse        `json:"pr"`
	PRReview  *TaskEventPRReviewResponse  `json:"prReview"`
	PRFinish  *TaskEventPRFinishResponse  `json:"prFinish"`
}

// ── PR Review schemas ─────────────────────────────────────────────────────────

type PRReviewPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	SprintID  string `path:"sprintId"  validate:"required,uuid"`
	TaskID    string `path:"taskId"    validate:"required,uuid"`
	PrID      string `path:"prId"      validate:"required,uuid"`
}

type PRReviewCommentPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	SprintID  string `path:"sprintId"  validate:"required,uuid"`
	TaskID    string `path:"taskId"    validate:"required,uuid"`
	PrID      string `path:"prId"      validate:"required,uuid"`
	CommentID string `path:"commentId" validate:"required,uuid"`
}

type CreateDraftReviewCommentBody struct {
	File    string `json:"file"    validate:"required"`
	Line    int32  `json:"line"    validate:"required,min=1"`
	Comment string `json:"comment" validate:"required,min=1,max=2500"`
}

type PublishDraftReviewBody struct {
	State   string `json:"state"   validate:"required,oneof=approved changes_requested commented"`
	Summary string `json:"summary" validate:"omitempty,max=500"`
}

type PRReviewCommentResponse struct {
	ID        string    `json:"id"`
	File      string    `json:"file"`
	Line      int32     `json:"line"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

type PublishedPRReviewResponse struct {
	ID        string                    `json:"id"`
	Author    *TaskEventUserResponse    `json:"author"`
	State     string                    `json:"state"`
	CreatedAt time.Time                 `json:"createdAt"`
	Comments  []PRReviewCommentResponse `json:"comments"`
}

type DraftPRReviewResponse struct {
	ID        string                    `json:"id"`
	State     string                    `json:"state"`
	CreatedAt time.Time                 `json:"createdAt"`
	Comments  []PRReviewCommentResponse `json:"comments"`
}

type CreateDraftReviewCommentResponse struct {
	ID        string    `json:"id"`
	File      string    `json:"file"`
	Line      int32     `json:"line"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

type ListPRReviewsResponse struct {
	Published []PublishedPRReviewResponse `json:"publisheds"`
	Draft     *DraftPRReviewResponse      `json:"draft"`
}
