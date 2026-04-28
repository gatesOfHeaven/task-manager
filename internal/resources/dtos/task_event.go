package dtos

import (
	"encoding/json"
	"time"
)

type TaskEventDTO struct {
	Event TaskEventDTOEvent

	Comment        *TaskEventDTOComment
	CommentChanges []TaskEventDTOCommentChange

	GitPush     *TaskEventDTOGitPush
	PullRequest *TaskEventDTOPullRequest
	Repository  *TaskEventDTORepository
	PRReview    *TaskEventDTOPRReview
	PRFinish    *TaskEventDTOPRFinish

	CommentUser      *TaskEventDTOUser
	PRAuthor         *TaskEventDTOUser
	ReviewAuthor     *TaskEventDTOUser
	FinishInitiator  *TaskEventDTOUser
}

func (t *TaskEventDTO) Scan(b []byte) error {
	var raw struct {
		Event json.RawMessage `json:"event"`

		Comment        json.RawMessage `json:"comment"`
		CommentChanges json.RawMessage `json:"comment_changes"`

		GitPush     json.RawMessage `json:"git_push"`
		PullRequest json.RawMessage `json:"pull_request"`
		Repository  json.RawMessage `json:"repository"`
		PRReview    json.RawMessage `json:"pr_review"`
		PRFinish    json.RawMessage `json:"pr_finish"`

		CommentUser     json.RawMessage `json:"comment_user"`
		PRAuthor        json.RawMessage `json:"pr_author"`
		ReviewAuthor    json.RawMessage `json:"review_author"`
		FinishInitiator json.RawMessage `json:"finish_initiator"`
	}

	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}

	// Event
	if len(raw.Event) > 0 {
		if err := json.Unmarshal(raw.Event, &t.Event); err != nil {
			return err
		}
	}

	// optional objects
	if err := unmarshalPtr(raw.Comment, &t.Comment); err != nil {
		return err
	}
	if err := unmarshalPtr(raw.GitPush, &t.GitPush); err != nil {
		return err
	}
	if err := unmarshalPtr(raw.PullRequest, &t.PullRequest); err != nil {
		return err
	}
	if err := unmarshalPtr(raw.Repository, &t.Repository); err != nil {
		return err
	}
	if err := unmarshalPtr(raw.PRReview, &t.PRReview); err != nil {
		return err
	}
	if err := unmarshalPtr(raw.PRFinish, &t.PRFinish); err != nil {
		return err
	}

	if err := unmarshalPtr(raw.CommentUser, &t.CommentUser); err != nil {
		return err
	}
	if err := unmarshalPtr(raw.PRAuthor, &t.PRAuthor); err != nil {
		return err
	}
	if err := unmarshalPtr(raw.ReviewAuthor, &t.ReviewAuthor); err != nil {
		return err
	}
	if err := unmarshalPtr(raw.FinishInitiator, &t.FinishInitiator); err != nil {
		return err
	}

	// slice
	if len(raw.CommentChanges) > 0 {
		if err := json.Unmarshal(raw.CommentChanges, &t.CommentChanges); err != nil {
			return err
		}
	}
	return nil
}

func unmarshalPtr[T any](data json.RawMessage, out **T) error {
	if out == nil {
		return nil
	}

	if len(data) == 0 || string(data) == "null" {
		*out = nil
		return nil
	}

	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*out = &v
	return nil
}

type TaskEventDTOEvent struct {
	ID        string     `json:"id"`
	Task      string     `json:"task"`
	Type      string     `json:"type"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type TaskEventDTOComment struct {
	ID        string     `json:"id"`
	Event     string     `json:"event"`
	User      string     `json:"user"`
	Content   *string    `json:"content"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type TaskEventDTOCommentChange struct {
	ID        string    `json:"id"`
	Comment   string    `json:"comment"`
	Field     string    `json:"field"`
	OldValue  *string   `json:"old_value"`
	NewValue  *string   `json:"new_value"`
	CreatedAt time.Time `json:"created_at"`
}

type TaskEventDTOGitPush struct {
	ID                string     `json:"id"`
	Event             string     `json:"event"`
	Repository        string     `json:"repository"`
	LastCommit        string     `json:"last_commit"`
	LastCommitMessage string     `json:"last_commit_message"`
	TotalCommitsCount *int32     `json:"total_commits_count"`
	GitUserID         int32      `json:"git_user_id"`
	GitUserName       *string    `json:"git_user_name"`
	GitUserUsername   string     `json:"git_user_username"`
	GitUserEmail      *string    `json:"git_user_email"`
	GitUserAvatarUrl  *string    `json:"git_user_avatar_url"`
	Branch            string     `json:"branch"`
	CreatedAt         time.Time  `json:"created_at"`
}

type TaskEventDTOPullRequest struct {
	ID               string    `json:"id"`
	Repository       string    `json:"repository"`
	ExternalPrNumber int32     `json:"external_pr_number"`
	Author           string    `json:"author"`
	Task             string    `json:"task"`
	Name             string    `json:"name"`
	State            string    `json:"state"`
	SourceBranch     string    `json:"source_branch"`
	TargetBranch     string    `json:"target_branch"`
	CreatedAt        time.Time `json:"created_at"`
}

type TaskEventDTORepository struct {
	ID         string    `json:"id"`
	Project    string    `json:"project"`
	Name       string    `json:"name"`
	GithostUrl string    `json:"githost_url"`
	CreatedAt  time.Time `json:"created_at"`
}

type TaskEventDTOPRReview struct {
	ID         string     `json:"id"`
	Event      string     `json:"event"`
	Pr         string     `json:"pr"`
	Author     string     `json:"author"`
	AuthorType string     `json:"author_type"`
	State      string     `json:"state"`
	Summary    *string    `json:"summary"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
}

type TaskEventDTOPRFinish struct {
	ID        string    `json:"id"`
	Event     string    `json:"event"`
	Pr        string    `json:"pr"`
	Initiator string    `json:"initiator"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
}

type TaskEventDTOUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}