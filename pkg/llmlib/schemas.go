package llmlib

// DiffFile is a parsed representation of one file in the MR diff.
// ValidLines contains every new-file line number present in the diff
// (added + lines and unchanged context lines). The LLM must only cite these.
type DiffFile struct {
	Path        string // NewPath, or OldPath for pure deletions
	OldPath     string // non-empty only for renames
	IsNew       bool
	IsDeleted   bool
	IsRenamed   bool
	IsGenerated bool
	IsCollapsed bool
	IsTooLarge  bool
	Diff        string // raw unified diff fragment for this file
	ValidLines  []int  // pre-parsed new-file line numbers; nil when TooLarge or Collapsed
}

// PRReviewInput is the internal data structure passed to the LLM executor.
type PRReviewInput struct {
	PRTitle         string
	PRDescription   string
	SourceBranch    string
	TargetBranch    string
	TaskDescription string
	Diff            string     // full raw unified diff (kept as fallback context)
	Files           []DiffFile // per-file view with pre-parsed ValidLines
}

// AIComment matches the pr_comments table structure.
type AIComment struct {
	FilePath string `json:"file_path"`
	Line     int    `json:"line"`
	Comment  string `json:"comment"`
}

// AIReviewResponse matches the pr_reviews table summary and state logic.
type AIReviewResponse struct {
	Summary    string      `json:"summary"`
	State      string      `json:"state"` // approved | changes_requested | commented
	Comments   []AIComment `json:"comments"`
	TokensUsed int         `json:"tokens_used"`
}
