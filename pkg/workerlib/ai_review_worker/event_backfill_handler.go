package ai_review_worker

import (
	"context"
	"fmt"
	"task-manager/internal/db"
	"task-manager/pkg/loglib"
)

type EventEnqueuer func(ctx context.Context, reviewID string, PRID string) error

func (h Handler) handleEventBackfillJob(ctx context.Context, job Job) error {
	return h.handleEventBackfill(ctx, job)
}

func (h Handler) handleEventBackfill(ctx context.Context, job Job) error {
	loglib.Logger.Info().
		Str("reviewId", job.ReviewID).
		Str("prId", job.PRID).
		Int("attempt", job.Attempt).
		Msg("ai review event backfill started")

	if err := h.validateEventBackfillJob(job); err != nil {
		loglib.Logger.Warn().
			Err(err).
			Str("reviewId", job.ReviewID).
			Str("prId", job.PRID).
			Int("attempt", job.Attempt).
			Msg("ai review event backfill validation failed")
		return err
	}

	alreadyLinked, err := h.ensureNoEvent(ctx, job)
	if err != nil {
		loglib.Logger.Error().
			Err(err).
			Str("reviewId", job.ReviewID).
			Str("prId", job.PRID).
			Int("attempt", job.Attempt).
			Msg("ai review event backfill: failed checking existing event")
		return err
	}
	if alreadyLinked {
		loglib.Logger.Info().
			Str("reviewId", job.ReviewID).
			Str("prId", job.PRID).
			Int("attempt", job.Attempt).
			Msg("ai review event backfill skipped: review already linked to event")
		return nil
	}

	taskID, err := h.resolveTaskID(ctx, job.PRID)
	if err != nil {
		loglib.Logger.Error().
			Err(err).
			Str("reviewId", job.ReviewID).
			Str("prId", job.PRID).
			Int("attempt", job.Attempt).
			Msg("ai review event backfill: failed resolving task id")
		return err
	}
	if taskID == "" {
		loglib.Logger.Info().
			Str("reviewId", job.ReviewID).
			Str("prId", job.PRID).
			Msg("ai review event backfill skipped: PR has no linked task")
		return nil
	}

	loglib.Logger.Info().
		Str("reviewId", job.ReviewID).
		Str("prId", job.PRID).
		Str("taskId", taskID).
		Int("attempt", job.Attempt).
		Msg("ai review event backfill: task resolved")

	var eventID string
	err = h.Persister.WithTx(ctx, func(tx db.DBTX) error {
		createdEventID, err := h.createTaskEvent(ctx, tx, taskID)
		if err != nil {
			return err
		}
		eventID = createdEventID

		loglib.Logger.Info().
			Str("reviewId", job.ReviewID).
			Str("prId", job.PRID).
			Str("taskId", taskID).
			Str("eventId", eventID).
			Int("attempt", job.Attempt).
			Msg("ai review event backfill: task event created")

		return h.attachEventToReview(ctx, tx, job.ReviewID, createdEventID)
	})
	if err != nil {
		loglib.Logger.Error().
			Err(err).
			Str("reviewId", job.ReviewID).
			Str("prId", job.PRID).
			Str("taskId", taskID).
			Str("eventId", eventID).
			Int("attempt", job.Attempt).
			Msg("ai review event backfill failed")
		return err
	}

	loglib.Logger.Info().
		Str("reviewId", job.ReviewID).
		Str("prId", job.PRID).
		Str("taskId", taskID).
		Str("eventId", eventID).
		Int("attempt", job.Attempt).
		Msg("ai review event backfill completed")

	return nil
}

func (h Handler) validateEventBackfillJob(job Job) error {
	if job.Type != EventJobTypeBackfillPRReview {
		return fmt.Errorf("%w: expected %q, got %q", ErrInvalidJob, EventJobTypeBackfillPRReview, job.Type)
	}
	if job.ReviewID == "" {
		return fmt.Errorf("%w: missing review_id", ErrInvalidJob)
	}
	if job.PRID == "" {
		return fmt.Errorf("%w: missing pr_id", ErrInvalidJob)
	}
	return nil
}

func (h Handler) ensureNoEvent(ctx context.Context, job Job) (bool, error) {
	if h.Persister == nil {
		return false, ErrPipelineUnavailable
	}

	eventID, err := h.Persister.GetPRReviewEventID(ctx, job.ReviewID)
	if err != nil {
		return false, err
	}
	return eventID != "", nil
}

func (h Handler) resolveTaskID(ctx context.Context, PRID string) (string, error) {
	if h.Persister == nil {
		return "", ErrPipelineUnavailable
	}
	return h.Persister.GetPullRequestTaskID(ctx, PRID)
}

func (h Handler) createTaskEvent(ctx context.Context, tx db.DBTX, taskID string) (string, error) {
	if h.Persister == nil {
		return "", ErrPipelineUnavailable
	}
	return h.Persister.CreateTaskEvent(ctx, tx, taskID, "pr:review")
}

func (h Handler) attachEventToReview(ctx context.Context, tx db.DBTX, reviewID string, eventID string) error {
	if h.Persister == nil {
		return ErrPipelineUnavailable
	}
	return h.Persister.AttachEventToPRReview(ctx, tx, reviewID, eventID)
}
