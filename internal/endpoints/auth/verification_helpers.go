package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"task-manager/pkg/redislib"
	"task-manager/pkg/workerlib"
	"time"
)

// enqueueVerificationEmail generates a fresh token, stores it in Redis,
// and pushes a send_verification_email job onto the mail queue.
func enqueueVerificationEmail(ctx context.Context, userID, email, name string) error {
	// Revoke existing token if any
	if oldToken, err := redislib.Client.Get(ctx, fmt.Sprintf("email_verify_user:%s", userID)).Result(); err == nil {
		redislib.Client.Del(ctx,
			fmt.Sprintf("email_verify:%s", oldToken),
			fmt.Sprintf("email_verify_user:%s", userID),
		)
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return err
	}
	token := hex.EncodeToString(tokenBytes)

	ttl := 24 * time.Hour
	redislib.Client.Set(ctx, fmt.Sprintf("email_verify:%s", token), userID, ttl)
	redislib.Client.Set(ctx, fmt.Sprintf("email_verify_user:%s", userID), token, ttl)

	job := workerlib.Job{
		Type:    workerlib.JobTypeSendVerificationEmail,
		UserID:  userID,
		Email:   email,
		Name:    name,
		Token:   token,
		Attempt: 0,
	}
	payload, _ := json.Marshal(job)
	redislib.Client.LPush(ctx, workerlib.MailQueueKey, string(payload))

	return nil
}
