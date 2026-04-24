package ai_review_worker

import "errors"

var (
	ErrInvalidJob          = errors.New("invalid ai review job")
	ErrPermanentFailure    = errors.New("permanent ai review failure")
	ErrTransientFailure    = errors.New("transient ai review failure")
	ErrReviewNotFound      = errors.New("review not found")
	ErrPipelineUnavailable = errors.New("ai pipeline unavailable")
)
