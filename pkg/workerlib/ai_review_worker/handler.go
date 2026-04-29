package ai_review_worker

import (
	"context"
	"encoding/json"
	"fmt"
	"task-manager/internal/db"
	"task-manager/pkg/envlib"
	"task-manager/pkg/loglib"
	"task-manager/pkg/redislib"
	"time"
)

type Handler struct {
	Pipeline             Pipeline
	Persister            Persister
	Retry                RetryPolicy
	EnqueueEventBackfill EventEnqueuer
}

func NewHandler(pipeline Pipeline, persister Persister) Handler {
	return Handler{
		Pipeline:  pipeline,
		Persister: persister,
		Retry:     DefaultRetryPolicy{},
	}
}

func (h Handler) Handle(ctx context.Context, job Job) error {
	return h.handle(ctx, job)
}

func (h Handler) handle(ctx context.Context, job Job) error {
	loglib.Logger.Info().Str("jobType", string(job.Type)).Str("prId", job.PRID).Msg("handling job")
	switch job.Type {
	case JobTypeAIReview:
		loglib.Logger.Info().Str("prId", job.PRID).Msg("processing AI review job")
		return h.handleReviewJob(ctx, job)
	case EventJobTypeBackfillPRReview:
		loglib.Logger.Info().Str("reviewId", job.ReviewID).Str("prId", job.PRID).Msg("processing event backfill job")
		return h.handleEventBackfillJob(ctx, Job{
			Type:     job.Type,
			ReviewID: job.ReviewID,
			PRID:     job.PRID,
			Attempt:  job.Attempt,
		})
	default:
		loglib.Logger.Error().Str("jobType", string(job.Type)).Str("prId", job.PRID).Msg("unknown job type")
		return fmt.Errorf("%w: unknown job type %q", ErrInvalidJob, job.Type)
	}
}

func (h Handler) handleReviewJob(ctx context.Context, job Job) error {
	if err := h.validateJob(job); err != nil {
		return err
	}
	loglib.Logger.Info().Str("prId", job.PRID).Msg("processing AI review job")
	reviewID, err := h.createPendingReview(ctx, job)
	if err != nil {
		loglib.Logger.Error().Err(err).Str("prId", job.PRID).Msg("failed to create pending review")
		return err
	}
	loglib.Logger.Info().Str("reviewId", reviewID).Str("prId", job.PRID).Msg("created pending review, running pipeline")

	input, err := h.buildInput(ctx, job)
	if err != nil {
		loglib.Logger.Error().Err(err).Str("reviewId", reviewID).Str("prId", job.PRID).Msg("failed to build pipeline input")
		return err
	}
	loglib.Logger.Info().Str("reviewId", reviewID).Str("prId", job.PRID).Str("MR_number", fmt.Sprint(input.MergeRequestIID)).Msg("built pipeline input, running pipeline")

	result, err := h.runPipeline(ctx, input)
	if err != nil {
		loglib.Logger.Error().Err(err).Str("reviewId", reviewID).Str("prId", job.PRID).Msg("pipeline run failed")
		return err
	}
	loglib.Logger.Info().Str("reviewId", reviewID).Str("prId", job.PRID).Str("MR_number", fmt.Sprint(result.Summary)).Msg("pipeline run complete, persisting result")

	if err := h.persistResult(ctx, reviewID, result, job.OrgID); err != nil {
		loglib.Logger.Error().Err(err).Str("reviewId", reviewID).Str("prId", job.PRID).Msg("failed to persist pipeline result")
		return err
	}

	loglib.Logger.Info().
		Str("reviewId", reviewID).
		Str("prId", job.PRID).
		Msg("ai review persisted, enqueueing event backfill")

	return h.enqueueEventBackfill(ctx, reviewID, job.PRID)
}

func (h Handler) validateJob(job Job) error {
	if job.Type != JobTypeAIReview {
		return fmt.Errorf("%w: expected %q, got %q", ErrInvalidJob, JobTypeAIReview, job.Type)
	}
	if job.PRID == "" {
		return fmt.Errorf("%w: missing pr_id", ErrInvalidJob)
	}
	return nil
}

func (h Handler) createPendingReview(ctx context.Context, job Job) (string, error) {
	if h.Persister == nil {
		return "", ErrPipelineUnavailable
	}
	return h.Persister.CreatePendingReview(ctx, job.PRID)
}

func (h Handler) buildInput(ctx context.Context, job Job) (Input, error) {
	target, err := h.Persister.GetPullRequestReviewTarget(ctx, job.PRID)
	if err != nil {
		return Input{}, err
	}

	return Input{
		PRID:            job.PRID,
		UserID:          job.UserID,
		RepositoryID:    target.RepositoryID,
		MergeRequestIID: target.MergeRequestIid,
	}, nil
}

func (h Handler) runPipeline(ctx context.Context, input Input) (Result, error) {
	if h.Pipeline == nil {
		return Result{}, ErrPipelineUnavailable
	}
	return h.Pipeline.Run(ctx, input)
}

func (h Handler) persistResult(ctx context.Context, reviewID string, result Result, orgID string) error {
	if h.Persister == nil {
		return ErrPipelineUnavailable
	}

	tokensUsed := result.TokensUsed
	tokensLeft := h.incrementOrgTokenUsage(ctx, orgID, tokensUsed)
	summary := fmt.Sprintf("%s\n\nAI review completed with %d token usage. %d tokens left", result.Summary, tokensUsed, tokensLeft)

	return h.Persister.WithTx(ctx, func(tx db.DBTX) error {
		if err := h.Persister.SaveSummary(ctx, tx, reviewID, summary); err != nil {
			return err
		}
		if err := h.Persister.SaveComments(ctx, tx, reviewID, result.Comments); err != nil {
			return err
		}
		return h.Persister.MarkCommented(ctx, tx, reviewID)
	})
}

// incrementOrgTokenUsage increments the daily token usage counter for the given org in Redis.
// It returns the number of tokens remaining for the day.
func (h Handler) incrementOrgTokenUsage(ctx context.Context, orgID string, tokensUsed int) int {
	if orgID == "" || tokensUsed <= 0 {
		return envlib.LLMConfig.DailyTokenLimit
	}

	key := fmt.Sprintf("org_token_usage:%s", orgID)
	newCount, err := redislib.Client.IncrBy(ctx, key, int64(tokensUsed)).Result()
	if err != nil {
		loglib.Logger.Error().Err(err).Str("orgId", orgID).Msg("failed to increment org token usage in Redis")
		return envlib.LLMConfig.DailyTokenLimit
	}

	if newCount == int64(tokensUsed) {
		// Key was just created; set TTL to expire at midnight of the next day
		now := time.Now()
		nextDay := now.AddDate(0, 0, 1)
		midnight := time.Date(nextDay.Year(), nextDay.Month(), nextDay.Day(), 0, 0, 0, 0, now.Location())
		ttl := time.Until(midnight)
		if err := redislib.Client.Expire(ctx, key, ttl).Err(); err != nil {
			loglib.Logger.Error().Err(err).Str("orgId", orgID).Msg("failed to set TTL on org token usage key")
		}
	}

	remaining := envlib.LLMConfig.DailyTokenLimit - int(newCount)
	if remaining < 0 {
		remaining = 0
	}
	return remaining
}

func (h Handler) enqueueEventBackfill(ctx context.Context, reviewID string, prID string) error {
	if h.EnqueueEventBackfill == nil {
		payload, err := json.Marshal(Job{
			Type:     EventJobTypeBackfillPRReview,
			ReviewID: reviewID,
			PRID:     prID,
			Attempt:  0,
		})
		if err != nil {
			return fmt.Errorf("marshal event backfill job: %w", err)
		}

		if err := redislib.Client.LPush(context.Background(), PRReviewEventBackfillQueueKey, string(payload)).Err(); err != nil {
			return fmt.Errorf("enqueue event backfill job: %w", err)
		}

		loglib.Logger.Info().
			Str("reviewId", reviewID).
			Str("prId", prID).
			Msg("queued pr review event backfill job")
		return nil
	}

	return h.EnqueueEventBackfill(ctx, reviewID, prID)
}
