## 1. Database Migration

- [x] 1.1 Create `.sql/migrations/000003_add_email_verified.up.sql` — `ALTER TABLE users ADD COLUMN email_verified bool NOT NULL DEFAULT false;`
- [x] 1.2 Create `.sql/migrations/000003_add_email_verified.down.sql` — `ALTER TABLE users DROP COLUMN email_verified;`
- [x] 1.3 Add `email_verified` column to the users table definition in `.sql/schema.sql`
- [x] 1.4 Add `MarkEmailVerified` query to `.sql/queries/users.sql` — `UPDATE users SET email_verified = true WHERE id = $1`
- [x] 1.5 Run `make sqlc` (or `sqlc generate`) to regenerate `internal/db/models.go` and `internal/db/users.sql.go` with the new column and query

## 2. Environment Config

- [x] 2.1 Add `MailerSendConfig` struct and fields to `pkg/envlib/` (`MAILERSEND_API_KEY`, `MAILERSEND_FROM_EMAIL`, `MAILERSEND_FROM_NAME`)
- [x] 2.2 Add `APP_URL` env var to `pkg/envlib/envlib.go` and load it in `Init()`

## 3. MailerSend Client

- [x] 3.1 Add `github.com/mailersend/mailersend-go` dependency (`go get`)
- [x] 3.2 Create `pkg/mailerlib/client.go` with `Init()` and `SendVerificationEmail(to, name, verifyURL string) error` using the SDK

## 4. Worker Infrastructure

- [x] 4.1 Create `pkg/workerlib/jobs.go` — define `Job` struct (`Type`, `UserID`, `Email`, `Name`, `Token string`, `Attempt int`) and constants (`JobTypeSendVerificationEmail`, queue key names)
- [x] 4.2 Create `pkg/workerlib/worker.go` — `Start()` func with BRPOP loop, job dispatch, exponential backoff retry (30s / 2m), dead-letter to `mail_queue_dead` after attempt 3
- [x] 4.3 Wire up `go workerlib.Start()` in `main.go` after Redis and mailer initialization

## 5. Email Template

- [x] 5.1 Create `internal/templates/verify_email.html` — clean HTML email with verification button linking to `{verifyURL}`, with fallback plain-text link

## 6. Verify Email Endpoint

- [x] 6.1 Create `internal/endpoints/auth/verify_email.go` — `GET /api/v1/auth/verify-email?token=` handler: GET token from Redis, 400 if missing, call `MarkEmailVerified`, DEL both Redis keys, return 200
- [x] 6.2 Register the new endpoint in the router

## 7. Resend Verification Endpoint

- [x] 7.1 Create `internal/endpoints/auth/resend_verification.go` — `POST /api/v1/auth/resend-verification` handler: lookup user by email, 404 if not found, 400 `already-verified` if verified, revoke old token keys, generate new token, SET both Redis keys (EX 86400), enqueue new job, return 200
- [x] 7.2 Register the new endpoint in the router

## 8. Modify Registration

- [x] 8.1 In `internal/endpoints/auth/register.go`, after `CreateUserWithPassword` succeeds: generate 32-byte crypto/rand hex token, SET both Redis keys, LPUSH `mail_queue` with job JSON

## 9. Modify Login Guard

- [x] 9.1 In `internal/endpoints/auth/login.go`, after password verification passes: query `email_verified` on the user; if `false`, return 403 with code `email-not-verified`

## 10. Backfill Existing Users

- [ ] 10.1 Before enabling login guard in production, run: `UPDATE users SET email_verified = true;` to avoid locking out existing accounts
