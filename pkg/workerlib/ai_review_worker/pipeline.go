package ai_review_worker

import (
	"context"
	"fmt"
	"task-manager/internal/integrations/gitlab"
	"task-manager/pkg/llmlib"
)

type Input struct {
	RepositoryID    int32
	MergeRequestIID int32
}

type Pipeline interface {
	Run(ctx context.Context, input Input) (Result, error)
}

type MRContextFetcher interface {
	FetchMergeRequestContext(repoID int32, iid int32) (gitlab.MergeRequestContext, error)
}

type ReviewExecutor interface {
	Execute(ctx context.Context, input llmlib.PRReviewInput) (llmlib.AIReviewResponse, error)
}

type ReviewPipeline struct {
	GitLab   MRContextFetcher
	Reviewer ReviewExecutor
}

func (p ReviewPipeline) Run(ctx context.Context, input Input) (Result, error) {
	if p.GitLab == nil {
		return Result{}, fmt.Errorf("gitlab context fetcher is nil")
	}
	if p.Reviewer == nil {
		return Result{}, fmt.Errorf("review executor is nil")
	}

	mrCtx, err := p.GitLab.FetchMergeRequestContext(input.RepositoryID, input.MergeRequestIID)
	if err != nil {
		return Result{}, err
	}

	reviewInput := llmlib.PRReviewInput{
		PRTitle:         mrCtx.Title,
		PRDescription:   "",
		Diff:            mrCtx.RawDiff,
		TaskDescription: "",
	}

	reviewResp, err := p.Reviewer.Execute(ctx, reviewInput)
	if err != nil {
		return Result{}, err
	}

	result := Result{
		Summary:  reviewResp.Summary,
		Comments: make([]Comment, 0, len(reviewResp.Comments)),
	}

	for _, c := range reviewResp.Comments {
		result.Comments = append(result.Comments, Comment{
			FilePath: c.FilePath,
			Line:     c.Line,
			Comment:  c.Comment,
		})
	}

	return result, nil
}
