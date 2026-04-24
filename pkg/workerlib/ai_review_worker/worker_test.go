package ai_review_worker

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWorker_parseJob(t *testing.T) {
	w := Worker{}

	payload, err := json.Marshal(Job{
		Type: JobTypeAIReview,
		prID: "pr-1",
	})
	require.NoError(t, err)

	job, err := w.parseJob(string(payload))
	require.NoError(t, err)
	require.Equal(t, JobTypeAIReview, job.Type)
	require.Equal(t, "pr-1", job.prID)
}

func TestWorker_parseJob_invalidJSON(t *testing.T) {
	w := Worker{}

	_, err := w.parseJob("{")
	require.Error(t, err)
}

func TestWorker_processJob_deadLettersAfterRetries(t *testing.T) {
	deadLettered := false

	w := Worker{
		Handler: Handler{
			Retry: DefaultRetryPolicy{},
		},
		DeadKey: "dead",
		DeadFn: func(ctx context.Context, deadKey string, payload string) error {
			deadLettered = true
			require.Equal(t, "dead", deadKey)
			require.NotEmpty(t, payload)
			return nil
		},
		SleepFn: func(d time.Duration) {},
	}

	err := w.processJob(context.Background(), Job{
		Type:    JobTypeAIReview,
		prID:    "pr-1",
		Attempt: 3,
	})
	require.NoError(t, err)
	require.True(t, deadLettered)
}
