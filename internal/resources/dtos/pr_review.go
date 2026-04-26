package dtos

import (
	"encoding/json"
	"time"
)

type PRReviewDTO struct {
	Review   PRReviewDTOReview
	Author   *PRReviewDTOAuthor
	Comments []PRReviewDTOComment
}

func (r *PRReviewDTO) Scan(b []byte) error {
	var raw struct {
		Review   json.RawMessage `json:"review"`
		Author   json.RawMessage `json:"author"`
		Comments json.RawMessage `json:"comments"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if len(raw.Review) > 0 {
		if err := json.Unmarshal(raw.Review, &r.Review); err != nil {
			return err
		}
	}
	if len(raw.Author) > 0 && string(raw.Author) != "null" {
		r.Author = &PRReviewDTOAuthor{}
		if err := json.Unmarshal(raw.Author, r.Author); err != nil {
			return err
		}
	}
	if len(raw.Comments) > 0 && string(raw.Comments) != "null" {
		if err := json.Unmarshal(raw.Comments, &r.Comments); err != nil {
			return err
		}
	}
	return nil
}

type PRReviewDTOReview struct {
	ID        string    `json:"id"`
	Pr        string    `json:"pr"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
}

type PRReviewDTOAuthor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PRReviewDTOComment struct {
	ID        string    `json:"id"`
	File      string    `json:"file"`
	Line      int32     `json:"line"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type DraftReviewDTO struct {
	ID        string              `json:"id"`
	Pr        string              `json:"pr"`
	State     string              `json:"state"`
	CreatedAt time.Time           `json:"created_at"`
	Comments  []PRReviewDTOComment `json:"comments"`
}

func (d *DraftReviewDTO) Scan(id, pr, state string, createdAt time.Time, commentsRaw []byte) error {
	d.ID = id
	d.Pr = pr
	d.State = state
	d.CreatedAt = createdAt
	if len(commentsRaw) > 0 && string(commentsRaw) != "null" {
		if err := json.Unmarshal(commentsRaw, &d.Comments); err != nil {
			return err
		}
	}
	return nil
}
