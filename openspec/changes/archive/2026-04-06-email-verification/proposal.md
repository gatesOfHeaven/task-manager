## Why

Users can currently register and immediately log in without confirming their email address, leaving the system open to fake accounts and undeliverable addresses. Email verification closes this gap and ensures every active account maps to a real, reachable inbox.

## What Changes

- Add `email_verified` column to the `users` table (DB migration 000003)
- Block login for unverified users with `403 email-not-verified`
- After registration, generate a short-lived token, store it in Redis, and enqueue a verification email job
- Background worker processes the Redis queue and sends HTML emails via MailerSend SDK, retrying on failure (exponential backoff, max 3 attempts, dead-letter after)
- New endpoint: `GET /api/v1/auth/verify-email?token=` — validates token, marks user verified
- New endpoint: `POST /api/v1/auth/resend-verification` — revokes old token and issues a fresh one

## Capabilities

### New Capabilities

- `email-verification`: Token-based email verification flow — token generation, Redis storage, queue enqueue, MailerSend delivery, verification endpoint, resend endpoint
- `mail-queue`: Redis-backed job queue with background worker, exponential-backoff retry, and dead-letter queue

### Modified Capabilities

- `user-registration`: Registration now enqueues a verification email and returns a user with `email_verified: false`
- `user-login`: Login now hard-blocks users whose email is not verified

## Impact

- **DB**: new migration, SQLC regeneration required (models + users.sql.go)
- **Redis**: two new key patterns (`email_verify:{token}`, `email_verify_user:{user_id}`), two new list keys (`mail_queue`, `mail_queue_dead`)
- **New packages**: `pkg/mailerlib`, `pkg/workerlib`
- **New dependency**: `github.com/mailersend/mailersend-go`
- **New env vars**: `MAILERSEND_API_KEY`, `MAILERSEND_FROM_EMAIL`, `MAILERSEND_FROM_NAME`, `APP_URL`
- **New files**: `internal/templates/verify_email.html`, `internal/endpoints/auth/verify_email.go`, `internal/endpoints/auth/resend_verification.go`
- **Modified files**: `register.go`, `login.go`, `main.go`, `pkg/envlib/envlib.go`
