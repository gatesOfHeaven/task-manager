package ai_review_worker

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"task-manager/pkg/llmlib"
	"task-manager/pkg/loglib"
	"task-manager/pkg/redislib"
)

var (
	handlerOnce sync.Once
	handler     Handler
)

func getHandler() Handler {
	handlerOnce.Do(func() {
		persister := NewSQLCPersister()
		pipeline := ReviewPipeline{
			Persister: persister,
			Reviewer:  llmlib.NewMockReviewExecutor(), // TODO: Replace with real executor when available
		}
		handler = NewHandler(pipeline, persister)
	})
	return handler
}

// TriggerAIReview is the entrypoint to trigger an AI review for a Pull Request.
// It enqueues a job into Redis to be processed by the AI review worker.
func TriggerAIReview(ctx context.Context, prID string, userID string) error {
	job := Job{
		Type:   JobTypeAIReview,
		PRID:   prID,
		UserID: userID,
	}
	loglib.Logger.Info().Str("pr_id", prID).Str("user_id", userID).Msg("triggering AI review")

	payload, err := json.Marshal(job)
	if err != nil {
		loglib.Logger.Error().Err(err).Str("pr_id", prID).Str("user_id", userID).Msg("failed to marshal AI review job")
		return fmt.Errorf("marshal ai review job: %w", err)
	}

	if err := redislib.Client.LPush(ctx, AIReviewQueueKey, string(payload)).Err(); err != nil {
		loglib.Logger.Error().Err(err).Str("pr_id", prID).Str("user_id", userID).Msg("failed to enqueue AI review job")
		return fmt.Errorf("enqueue ai review job: %w", err)
	}

	return nil
}

// InitAndStartWorker initializes the singleton handler and starts the workers.
func InitAndStartWorker() {
	h := getHandler()
	go StartReviewWorker(h)
	go StartEventBackfillWorker(h)
}
