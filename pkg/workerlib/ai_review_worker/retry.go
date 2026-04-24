package ai_review_worker

import (
	"time"
)

const maxAttempts = 3

var backoffDurations = []time.Duration{
	30 * time.Second,
	2 * time.Minute,
}

type RetryPolicy interface {
	ShouldRetry(err error) bool
	NextBackoff(attempt int) time.Duration
	IsDeadLetter(attempt int) bool
}

type DefaultRetryPolicy struct{}

func (DefaultRetryPolicy) ShouldRetry(err error) bool {
	return err != nil
}

func (DefaultRetryPolicy) NextBackoff(attempt int) time.Duration {
	if attempt <= 0 {
		return backoffDurations[0]
	}
	if attempt-1 >= len(backoffDurations) {
		return backoffDurations[len(backoffDurations)-1]
	}
	return backoffDurations[attempt-1]
}

func (DefaultRetryPolicy) IsDeadLetter(attempt int) bool {
	return attempt >= maxAttempts
}
