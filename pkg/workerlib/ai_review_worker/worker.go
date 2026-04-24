package ai_review_worker

import (
	"context"
	"encoding/json"
	"time"

	"task-manager/pkg/loglib"
	"task-manager/pkg/redislib"
)

type Worker struct {
	Handler   Handler
	QueueKey  string
	DeadKey   string
	Name      string
	EnqueueFn func(ctx context.Context, queueKey string, payload string) error
	DeadFn    func(ctx context.Context, deadKey string, payload string) error
	SleepFn   func(d time.Duration)
}

func newWorker(handler Handler, queueKey, deadKey, name string) Worker {
	return Worker{
		Handler:  handler,
		QueueKey: queueKey,
		DeadKey:  deadKey,
		Name:     name,
	}
}
func StartReviewWorker(handler Handler) {
	newWorker(handler, AIReviewQueueKey, AIReviewDeadLetterKey, "ai review worker").Run()
}

func StartEventBackfillWorker(handler Handler) {
	newWorker(handler, PRReviewEventBackfillQueueKey, PRReviewEventBackfillDeadLetterKey, "event backfill worker").Run()
}

func (w Worker) Run() {
	if w.SleepFn == nil {
		w.SleepFn = time.Sleep
	}

	loglib.Logger.Info().Str("worker", w.Name).Msg("started")

	for {
		raw, err := redislib.Client.BRPop(context.Background(), 5*time.Second, w.QueueKey).Result()
		if err != nil {
			continue
		}
		if len(raw) < 2 {
			continue
		}

		job, err := w.parseJob(raw[1])
		if err != nil {
			loglib.Logger.Error().Err(err).Str("worker", w.Name).Msg("failed to parse job")
			continue
		}

		if err := w.processJob(context.Background(), job); err != nil {
			loglib.Logger.Error().Err(err).Str("worker", w.Name).Msg("job failed")
		}
	}
}

func (w Worker) processJob(ctx context.Context, job Job) error {
	err := w.Handler.Handle(ctx, job)
	if err == nil {
		return nil
	}

	if w.Handler.Retry == nil || !w.Handler.Retry.ShouldRetry(err) {
		return w.deadLetter(job)
	}

	job.Attempt++
	if w.Handler.Retry.IsDeadLetter(job.Attempt) {
		return w.deadLetter(job)
	}

	if w.SleepFn != nil {
		w.SleepFn(w.Handler.Retry.NextBackoff(job.Attempt))
	}
	return w.enqueue(job)
}

func (w Worker) deadLetter(job Job) error {
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}

	if w.DeadFn != nil {
		return w.DeadFn(context.Background(), w.DeadKey, string(payload))
	}

	return redislib.Client.LPush(context.Background(), w.DeadKey, string(payload)).Err()
}

func (w Worker) enqueue(job Job) error {
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}

	if w.EnqueueFn != nil {
		return w.EnqueueFn(context.Background(), w.QueueKey, string(payload))
	}

	return redislib.Client.LPush(context.Background(), w.QueueKey, string(payload)).Err()
}

func (w Worker) parseJob(payload string) (Job, error) {
	var job Job
	if err := json.Unmarshal([]byte(payload), &job); err != nil {
		return Job{}, err
	}
	return job, nil
}
