package ai_review_worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"task-manager/internal/db"

	"github.com/stretchr/testify/require"
)

type fakePipeline struct {
	runFunc func(ctx context.Context, input Input) (Result, error)
}

func (f fakePipeline) Run(ctx context.Context, input Input) (Result, error) {
	return f.runFunc(ctx, input)
}

type fakePersister struct {
	createPendingReviewFunc func(ctx context.Context, prID string) (string, error)
	withTxFunc              func(ctx context.Context, fn func(tx db.DBTX) error) error
	saveSummaryFunc         func(ctx context.Context, tx db.DBTX, reviewID string, summary string) error
	saveCommentsFunc        func(ctx context.Context, tx db.DBTX, reviewID string, comments []Comment) error
	markCommentedFunc       func(ctx context.Context, tx db.DBTX, reviewID string) error

	getReviewEventIDFunc           func(ctx context.Context, reviewID string) (string, error)
	getTaskIDFunc                  func(ctx context.Context, prID string) (string, error)
	getPullRequestReviewTargetFunc func(ctx context.Context, prID string) (db.GetPullRequestReviewTargetRow, error)
	getRepositoryContextByPRIDFunc func(ctx context.Context, prID string) (db.PullRequestEventContextRow, error)
	getTaskEventIDFunc             func(ctx context.Context, taskID string) (string, error)
	createTaskEventFunc            func(ctx context.Context, tx db.DBTX, taskID string, eventType string) (string, error)
	attachEventFunc                func(ctx context.Context, tx db.DBTX, reviewID string, eventID string) error
}

func (f fakePersister) GetPullRequestReviewTarget(ctx context.Context, prID string) (db.GetPullRequestReviewTargetRow, error) {
	return f.getPullRequestReviewTargetFunc(ctx, prID)
}

func (f fakePersister) GetRepositoryContextByPRID(ctx context.Context, prID string) (db.PullRequestEventContextRow, error) {
	return f.getRepositoryContextByPRIDFunc(ctx, prID)
}

func (f fakePersister) CreatePendingReview(ctx context.Context, prID string) (string, error) {
	return f.createPendingReviewFunc(ctx, prID)
}

func (f fakePersister) WithTx(ctx context.Context, fn func(tx db.DBTX) error) error {
	return f.withTxFunc(ctx, fn)
}

func (f fakePersister) SaveSummary(ctx context.Context, tx db.DBTX, reviewID string, summary string) error {
	return f.saveSummaryFunc(ctx, tx, reviewID, summary)
}

func (f fakePersister) SaveComments(ctx context.Context, tx db.DBTX, reviewID string, comments []Comment) error {
	return f.saveCommentsFunc(ctx, tx, reviewID, comments)
}

func (f fakePersister) MarkCommented(ctx context.Context, tx db.DBTX, reviewID string) error {
	return f.markCommentedFunc(ctx, tx, reviewID)
}

func (f fakePersister) GetPRReviewEventID(ctx context.Context, reviewID string) (string, error) {
	return f.getReviewEventIDFunc(ctx, reviewID)
}

func (f fakePersister) GetPullRequestTaskID(ctx context.Context, prID string) (string, error) {
	return f.getTaskIDFunc(ctx, prID)
}

func (f fakePersister) CreateTaskEvent(ctx context.Context, tx db.DBTX, taskID string, eventType string) (string, error) {
	return f.createTaskEventFunc(ctx, tx, taskID, eventType)
}

func (f fakePersister) AttachEventToPRReview(ctx context.Context, tx db.DBTX, reviewID string, eventID string) error {
	return f.attachEventFunc(ctx, tx, reviewID, eventID)
}

func TestHandler_validateJob(t *testing.T) {
	h := Handler{}

	tests := []struct {
		name    string
		job     Job
		wantErr bool
	}{
		{
			name: "valid",
			job:  Job{Type: JobTypeAIReview, PRID: "pr-1"},
		},
		{
			name:    "invalid type",
			job:     Job{Type: "bad", PRID: "pr-1"},
			wantErr: true,
		},
		{
			name:    "missing pr id",
			job:     Job{Type: JobTypeAIReview},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := h.validateJob(tt.job)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestHandler_handleReviewJob(t *testing.T) {
	ctx := context.Background()

	var createdReviewID string
	var pipelineInput Input
	var backfillQueued bool

	h := Handler{
		Pipeline: fakePipeline{
			runFunc: func(ctx context.Context, input Input) (Result, error) {
				pipelineInput = input
				return Result{
					Summary: "summary",
					Comments: []Comment{
						{FilePath: "a.go", Line: 10, Comment: "fix"},
					},
				}, nil
			},
		},
		Persister: fakePersister{
			createPendingReviewFunc: func(ctx context.Context, prID string) (string, error) {
				require.Equal(t, "pr-1", prID)
				createdReviewID = "review-1"
				return createdReviewID, nil
			},
			withTxFunc: func(ctx context.Context, fn func(tx db.DBTX) error) error {
				return fn(nil)
			},
			saveSummaryFunc: func(ctx context.Context, tx db.DBTX, reviewID string, summary string) error {
				require.Equal(t, "review-1", reviewID)
				require.Equal(t, "summary", summary)
				return nil
			},
			saveCommentsFunc: func(ctx context.Context, tx db.DBTX, reviewID string, comments []Comment) error {
				require.Equal(t, "review-1", reviewID)
				require.Len(t, comments, 1)
				return nil
			},
			markCommentedFunc: func(ctx context.Context, tx db.DBTX, reviewID string) error {
				require.Equal(t, "review-1", reviewID)
				return nil
			},
			getPullRequestReviewTargetFunc: func(ctx context.Context, prID string) (db.GetPullRequestReviewTargetRow, error) {
				return db.GetPullRequestReviewTargetRow{
					RepositoryID:    123,
					MergeRequestIid: 1,
				}, nil
			},
		},
		EnqueueEventBackfill: func(ctx context.Context, reviewID string, prID string) error {
			backfillQueued = true
			require.Equal(t, "review-1", reviewID)
			require.Equal(t, "pr-1", prID)
			return nil
		},
	}

	err := h.handleReviewJob(ctx, Job{Type: JobTypeAIReview, PRID: "pr-1"})
	require.NoError(t, err)
	require.Equal(t, "review-1", createdReviewID)
	require.Equal(t, Input{
		PRID:            "pr-1",
		RepositoryID:    123,
		MergeRequestIID: 1,
	}, pipelineInput)
	require.True(t, backfillQueued)
}

func TestHandler_handleEventBackfillJob(t *testing.T) {
	ctx := context.Background()

	var taskRequested string
	var eventCreated string
	var reviewAttached string
	var attachedEvent string

	h := Handler{
		Persister: fakePersister{
			getReviewEventIDFunc: func(ctx context.Context, reviewID string) (string, error) {
				return "", nil
			},
			getTaskIDFunc: func(ctx context.Context, prID string) (string, error) {
				taskRequested = prID
				return "task-1", nil
			},
			withTxFunc: func(ctx context.Context, fn func(tx db.DBTX) error) error {
				return fn(nil)
			},
			createTaskEventFunc: func(ctx context.Context, tx db.DBTX, taskID string, eventType string) (string, error) {
				require.Equal(t, "task-1", taskID)
				require.Equal(t, "pr:review", eventType)
				eventCreated = "event-1"
				return eventCreated, nil
			},
			attachEventFunc: func(ctx context.Context, tx db.DBTX, reviewID string, eventID string) error {
				reviewAttached = reviewID
				attachedEvent = eventID
				return nil
			},
		},
	}

	err := h.handleEventBackfill(ctx, Job{
		Type:     EventJobTypeBackfillPRReview,
		ReviewID: "review-1",
		PRID:     "pr-1",
	})
	require.NoError(t, err)
	require.Equal(t, "pr-1", taskRequested)
	require.Equal(t, "event-1", eventCreated)
	require.Equal(t, "review-1", reviewAttached)
	require.Equal(t, "event-1", attachedEvent)
}

func TestHandler_handleEventBackfillJob_skipsWhenAlreadyLinked(t *testing.T) {
	ctx := context.Background()

	called := false
	h := Handler{
		Persister: fakePersister{
			getReviewEventIDFunc: func(ctx context.Context, reviewID string) (string, error) {
				return "event-1", nil
			},
			getTaskIDFunc: func(ctx context.Context, prID string) (string, error) {
				called = true
				return "task-1", nil
			},
		},
	}

	err := h.handleEventBackfill(ctx, Job{
		Type:     EventJobTypeBackfillPRReview,
		ReviewID: "review-1",
		PRID:     "pr-1",
	})
	require.NoError(t, err)
	require.False(t, called)
}

func TestHandler_handleEventBackfillJob_validation(t *testing.T) {
	h := Handler{}

	err := h.validateEventBackfillJob(Job{
		Type: EventJobTypeBackfillPRReview,
		PRID: "pr-1",
	})
	require.Error(t, err)
}

func TestDefaultRetryPolicy(t *testing.T) {
	p := DefaultRetryPolicy{}

	require.True(t, p.ShouldRetry(errors.New("boom")))
	require.False(t, p.ShouldRetry(nil))
	require.Equal(t, 30*time.Second, p.NextBackoff(1))
	require.Equal(t, 2*time.Minute, p.NextBackoff(2))
	require.Equal(t, 2*time.Minute, p.NextBackoff(10))
	require.False(t, p.IsDeadLetter(1))
	require.True(t, p.IsDeadLetter(3))
}
