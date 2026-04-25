package mail_worker

import (
	"context"
	"encoding/json"
	"fmt"
	"task-manager/pkg/envlib"
	"task-manager/pkg/loglib"
	"task-manager/pkg/mailerlib"
	"task-manager/pkg/redislib"
	"time"
)

var backoffDurations = []time.Duration{
	30 * time.Second,
	2 * time.Minute,
}

const maxAttempts = 3

func Start() {
	loglib.Logger.Info().Msg("mail worker started")
	for {
		result, err := redislib.Client.BRPop(context.Background(), 5*time.Second, MailQueueKey).Result()
		if err != nil {
			// BRPop returns redis.Nil on timeout — expected, just loop again
			continue
		}
		if len(result) < 2 {
			continue
		}

		var job Job
		if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
			loglib.Logger.Error().Msgf("mail worker: failed to parse job: %v", err)
			continue
		}

		if err := dispatch(job); err != nil {
			handleFailure(job, err)
		}
	}
}

func dispatch(job Job) error {
	switch job.Type {
	case JobTypeSendVerificationEmail:
		return handleSendVerificationEmail(job)
	case JobTypeSendInviteEmail:
		return handleSendInviteEmail(job)
	default:
		return fmt.Errorf("unknown job type: %s", job.Type)
	}
}

func handleSendVerificationEmail(job Job) error {
	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", envlib.AppConfig.UI_URL, job.Token)
	return mailerlib.SendVerificationEmail(job.Email, job.Name, verifyURL)
}

func handleSendInviteEmail(job Job) error {
	inviteURL := fmt.Sprintf("%s/invite/accept?token=%s", envlib.AppConfig.UI_URL, job.Token)
	return mailerlib.SendInviteEmail(job.Email, job.Name, job.OrgName, inviteURL)
}

func handleFailure(job Job, err error) {
	ctx := context.Background()
	job.Attempt++

	if job.Attempt >= maxAttempts {
		payload, _ := json.Marshal(job)
		redislib.Client.LPush(ctx, MailDeadLetterKey, string(payload))
		loglib.Logger.Error().Msgf("mail worker: job dead-lettered after %d attempts: %v | job: %s", maxAttempts, err, string(payload))
		return
	}

	sleep := backoffDurations[job.Attempt-1]
	loglib.Logger.Info().Msgf("mail worker: send failed (attempt %d), retrying in %s: %v", job.Attempt, sleep, err)
	time.Sleep(sleep)

	payload, _ := json.Marshal(job)
	redislib.Client.LPush(ctx, MailQueueKey, string(payload))
}
