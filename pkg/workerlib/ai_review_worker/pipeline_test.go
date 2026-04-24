package ai_review_worker

import (
	"context"
	"errors"
	"testing"

	"task-manager/internal/integrations/gitlab"
	"task-manager/pkg/llmlib"

	"github.com/stretchr/testify/require"
)

type mockGitLabFetcher struct {
	fetchFunc func(repoID int32, iid int32) (gitlab.MergeRequestContext, error)
}

func (m mockGitLabFetcher) FetchMergeRequestContext(repoID int32, iid int32) (gitlab.MergeRequestContext, error) {
	return m.fetchFunc(repoID, iid)
}

type mockReviewExecutor struct {
	executeFunc func(ctx context.Context, input llmlib.PRReviewInput) (llmlib.AIReviewResponse, error)
}

func (m mockReviewExecutor) Execute(ctx context.Context, input llmlib.PRReviewInput) (llmlib.AIReviewResponse, error) {
	return m.executeFunc(ctx, input)
}

func TestReviewPipeline_Run(t *testing.T) {
	t.Parallel()

	gitlabFetcher := mockGitLabFetcher{
		fetchFunc: func(repoID int32, iid int32) (gitlab.MergeRequestContext, error) {
			require.Equal(t, int32(11), repoID)
			require.Equal(t, int32(22), iid)

			return gitlab.MergeRequestContext{
				ProjectID:       11,
				MergeRequestIID: 22,
				Title:           "Add review pipeline",
				SourceBranch:    "feature/review",
				TargetBranch:    "main",
				Overflow:        false,
				RawDiff:         "diff --git a/main.go b/main.go",
			}, nil
		},
	}

	reviewer := mockReviewExecutor{
		executeFunc: func(ctx context.Context, input llmlib.PRReviewInput) (llmlib.AIReviewResponse, error) {
			require.NotNil(t, ctx)
			require.Equal(t, "Add review pipeline", input.PRTitle)
			require.Equal(t, "diff --git a/main.go b/main.go", input.Diff)

			return llmlib.AIReviewResponse{
				Summary: "Looks good overall.",
				State:   "commented",
				Comments: []llmlib.AIComment{
					{
						FilePath: "main.go",
						Line:     10,
						Comment:  "Consider extracting this logic into a helper.",
					},
				},
			}, nil
		},
	}

	pipeline := ReviewPipeline{
		GitLab:   gitlabFetcher,
		Reviewer: reviewer,
	}

	result, err := pipeline.Run(context.Background(), Input{
		RepositoryID:    11,
		MergeRequestIID: 22,
	})
	require.NoError(t, err)
	require.Equal(t, "Looks good overall.", result.Summary)
	require.Len(t, result.Comments, 1)
	require.Equal(t, Comment{
		FilePath: "main.go",
		Line:     10,
		Comment:  "Consider extracting this logic into a helper.",
	}, result.Comments[0])
}

func TestReviewPipeline_Run_GitLabError(t *testing.T) {
	t.Parallel()

	pipeline := ReviewPipeline{
		GitLab: mockGitLabFetcher{
			fetchFunc: func(repoID int32, iid int32) (gitlab.MergeRequestContext, error) {
				return gitlab.MergeRequestContext{}, errors.New("fetch failed")
			},
		},
		Reviewer: mockReviewExecutor{
			executeFunc: func(ctx context.Context, input llmlib.PRReviewInput) (llmlib.AIReviewResponse, error) {
				t.Fatal("review executor should not be called on fetch error")
				return llmlib.AIReviewResponse{}, nil
			},
		},
	}

	_, err := pipeline.Run(context.Background(), Input{
		RepositoryID:    11,
		MergeRequestIID: 22,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "fetch failed")
}

func TestReviewPipeline_Run_ReviewerError(t *testing.T) {
	t.Parallel()

	pipeline := ReviewPipeline{
		GitLab: mockGitLabFetcher{
			fetchFunc: func(repoID int32, iid int32) (gitlab.MergeRequestContext, error) {
				return gitlab.MergeRequestContext{
					Title:   "Add review pipeline",
					RawDiff: "diff --git a/main.go b/main.go",
				}, nil
			},
		},
		Reviewer: mockReviewExecutor{
			executeFunc: func(ctx context.Context, input llmlib.PRReviewInput) (llmlib.AIReviewResponse, error) {
				return llmlib.AIReviewResponse{}, errors.New("review failed")
			},
		},
	}

	_, err := pipeline.Run(context.Background(), Input{
		RepositoryID:    11,
		MergeRequestIID: 22,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "review failed")
}
