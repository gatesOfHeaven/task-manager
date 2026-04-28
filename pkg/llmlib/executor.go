package llmlib

import (
	"context"
	"fmt"
)

type ReviewExecutor interface {
	Execute(ctx context.Context, input PRReviewInput) (AIReviewResponse, error)
}

// EinoReviewExecutor calls the LLM via eino with full PR context.
type EinoReviewExecutor struct{}

func NewEinoReviewExecutor() ReviewExecutor {
	return EinoReviewExecutor{}
}

func (EinoReviewExecutor) Execute(ctx context.Context, input PRReviewInput) (AIReviewResponse, error) {
	cm, err := NewChatModel(ctx)
	if err != nil {
		return AIReviewResponse{}, fmt.Errorf("init chat model: %w", err)
	}

	resp, err := InvokeReview(ctx, cm, input)
	if err != nil {
		return AIReviewResponse{}, err
	}

	return *resp, nil
}

// MockReviewExecutor returns a hardcoded response, used in tests and local dev.
type MockReviewExecutor struct{}

func NewMockReviewExecutor() ReviewExecutor {
	return MockReviewExecutor{}
}

func (MockReviewExecutor) Execute(_ context.Context, _ PRReviewInput) (AIReviewResponse, error) {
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
