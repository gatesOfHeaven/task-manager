package llmlib

// AIComment matches the pr_comments table structure
type AIComment struct {
	FilePath string `json:"file_path"`
	Line     int    `json:"line"`
	Comment  string `json:"comment"`
}

// AIReviewResponse matches the pr_reviews table summary and state logic
type AIReviewResponse struct {
	Summary  string      `json:"summary"`
	State    string      `json:"state"` // approved, changes_requested, commented
	Comments []AIComment `json:"comments"`
}

// PRReviewInput is the internal data structure passed to the agent
type PRReviewInput struct {
	PRTitle         string
	PRDescription   string
	Diff            string
	TaskDescription string
}
