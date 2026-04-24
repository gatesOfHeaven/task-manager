package llmlib

import "context"

type ReviewExecutor interface {
	Execute(ctx context.Context, input PRReviewInput) (AIReviewResponse, error)
}

type MockReviewExecutor struct{}

func NewMockReviewExecutor() ReviewExecutor {
	return MockReviewExecutor{}
}

func (MockReviewExecutor) Execute(ctx context.Context, input PRReviewInput) (AIReviewResponse, error) {
	_ = ctx

	return AIReviewResponse{
		Summary: "Mock review generated successfully.",
		State:   "commented",
		Comments: []AIComment{
			{
				FilePath: "main.go",
				Line:     1,
				Comment:  "Mock comment: consider reviewing this file structure.",
			},
		},
	}, nil
}
