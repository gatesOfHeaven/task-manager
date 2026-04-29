package ai_review_worker

const (
	JobTypeAIReview = "ai_review"

	AIReviewQueueKey      = "ai_review_queue"
	AIReviewDeadLetterKey = "ai_review_queue_dead"
)

const (
	EventJobTypeBackfillPRReview = "backfill_pr_review_event"

	PRReviewEventBackfillQueueKey      = "pr_review_event_backfill_queue"
	PRReviewEventBackfillDeadLetterKey = "pr_review_event_backfill_queue_dead"
)

type Job struct {
	Type     string `json:"type"`
	PRID     string `json:"pr_id"`
	ReviewID string `json:"review_id"`
	UserID   string `json:"user_id"`
	OrgID    string `json:"org_id"`
	Attempt  int    `json:"attempt"`
}

type Result struct {
	Summary    string    `json:"summary"`
	Comments   []Comment `json:"comments"`
	TokensUsed int       `json:"tokens_used"`
}

type Comment struct {
	FilePath string `json:"file_path"`
	Line     int    `json:"line"`
	Comment  string `json:"comment"`
}
