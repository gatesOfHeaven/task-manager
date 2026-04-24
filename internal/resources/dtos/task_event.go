package dtos

import (
	"encoding/json"
	"task-manager/internal/db"
)

type TaskEventDTO struct {
	Event          db.TaskEvent

	Comment        *db.TaskEventComment
	CommentChanges []db.TaskEventCommentChange

	GitPush        *db.TaskEventGitPush
	PullRequest    *db.PullRequest
	Repository     *db.Repository
	PRReview       *db.PrReview

	CommentUser    *db.User
	PRAuthor       *db.User
	ReviewAuthor   *db.User
}

func (t *TaskEventDTO) FillFromJSON(b []byte) error {
	var raw struct {
		Event          json.RawMessage `json:"event"`

		Comment        json.RawMessage `json:"comment"`
		CommentChanges json.RawMessage `json:"comment_changes"`

		GitPush        json.RawMessage `json:"git_push"`
		PullRequest    json.RawMessage `json:"pull_request"`
		Repository     json.RawMessage `json:"repository"`
		PRReview       json.RawMessage `json:"pr_review"`

		CommentUser    json.RawMessage `json:"comment_user"`
		PRAuthor       json.RawMessage `json:"pr_author"`
		ReviewAuthor   json.RawMessage `json:"review_author"`
	}

	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if err := json.Unmarshal(raw.Event, &t.Event); err != nil {
		return err
	}

	unmarshalPtr(raw.Comment, &t.Comment)
	unmarshalPtr(raw.GitPush, &t.GitPush)
	unmarshalPtr(raw.PullRequest, &t.PullRequest)
	unmarshalPtr(raw.Repository, &t.Repository)
	unmarshalPtr(raw.PRReview, &t.PRReview)

	unmarshalPtr(raw.CommentUser, &t.CommentUser)
	unmarshalPtr(raw.PRAuthor, &t.PRAuthor)
	unmarshalPtr(raw.ReviewAuthor, &t.ReviewAuthor)

	if len(raw.CommentChanges) > 0 {
		if err := json.Unmarshal(raw.CommentChanges, &t.CommentChanges); err != nil {
			return err
		}
	}
	return nil
}

func unmarshalPtr[T any](data json.RawMessage, out **T) {
	if len(data) == 0 || string(data) == "null" {
		*out = nil
		return
	}

	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		*out = nil
		return
	}

	*out = &v
}