## Context

The project uses fasthttp, pgx/v5 (PostgreSQL), Redis (`pkg/redislib`), and SQLC for DB query generation. Auth is JWT-based. Redis is already initialized at startup. There is no existing mailer or worker infrastructure.

Current registration creates a user and returns immediately. Login issues JWT tokens without any email check. The `users` table has no `email_verified` column.

## Goals / Non-Goals

**Goals:**
- Block login for users who have not verified their email
- Send a verification email on registration via MailerSend
- Provide a token-based verification endpoint
- Provide a resend endpoint for expired or lost emails
- Retry failed mail sends with exponential backoff; dead-letter after max attempts

**Non-Goals:**
- OAuth/social login verification (those providers guarantee email ownership)
- Email change verification (out of scope)
- Admin tooling to manually verify users
- Rate-limiting the resend endpoint (future concern)

## Decisions

### 1. Redis list as queue (vs. dedicated queue like Asynq/River)

**Decision**: Use a plain Redis list (`LPUSH` / `BRPOP`) with a JSON payload.

**Rationale**: The project already has a Redis client. A list queue is trivial to reason about, requires no new infrastructure, and is sufficient for low-volume transactional email. Migrating to Asynq later is straightforward if volume demands it.

**Alternative considered**: `github.com/hibiken/asynq` — adds retry, scheduling, and a UI dashboard, but is significant added complexity for a single job type.

### 2. Two Redis keys per pending verification (forward + reverse)

**Decision**: Store both `email_verify:{token} → user_id` and `email_verify_user:{user_id} → token`, both with identical 24h TTL.

**Rationale**: The verify endpoint needs `user_id` from a `token` (forward lookup). The resend endpoint needs the current `token` from a `user_id` to revoke it before issuing a new one (reverse lookup). Without the reverse key, revocation would require a Redis SCAN which is expensive and non-atomic.

**Alternative considered**: Store only the forward key and skip revocation on resend — simpler, but allows multiple valid tokens for the same user simultaneously.

### 3. Exponential backoff inside the worker (vs. delayed re-queue)

**Decision**: Worker sleeps (`time.Sleep`) before re-queuing a failed job with `attempt+1`.

Backoff schedule:
- attempt 1 → sleep 30s then re-queue
- attempt 2 → sleep 2m then re-queue
- attempt 3 → push to `mail_queue_dead`, log error, drop

**Rationale**: Simple to implement without a scheduler. The worker is a single goroutine so sleeping doesn't block other workers. Dead-letter queue allows manual inspection or replay.

**Alternative considered**: Re-queue immediately with a `not_before` timestamp and skip in the worker until ready — avoids sleep blocking but adds timestamp parsing complexity.

### 4. MailerSend official Go SDK

**Decision**: Use `github.com/mailersend/mailersend-go`.

**Rationale**: Handles auth headers, request marshalling, and error parsing. Less code than a raw HTTP wrapper.

### 5. Crypto-random hex token (vs. UUID)

**Decision**: Generate 32 bytes from `crypto/rand`, encode as hex (64-char string).

**Rationale**: Higher entropy than UUID v4 (256 bits vs 122 bits). No dependency on UUID library. Unguessable even with knowledge of timing.

### 6. Hard login block for unverified users

**Decision**: Return `403 email-not-verified` if `email_verified = false` at login time.

**Rationale**: Agreed requirement. Frontend can detect the specific error code and show a resend prompt rather than a generic error.

## Risks / Trade-offs

- **Worker crash loses in-flight job** → The job is popped from the queue before processing. If the worker crashes mid-send, the job is lost. Mitigation: use `BRPOP` with a short timeout and implement a retry loop at the worker level; a reliable queue (Asynq) solves this properly if needed later.
- **Redis restart loses pending queue** → Redis persistence (AOF/RDB) should be enabled in production. Token keys are also lost on restart, requiring users to resend.
- **MailerSend API key exposure** → Key must be injected via env var, never committed. Rotate immediately if leaked.
- **Token brute-force** → 256-bit token space makes brute-force infeasible. Redis TTL of 24h limits the window.

## Migration Plan

1. Deploy DB migration 000003 (`ALTER TABLE users ADD COLUMN email_verified bool NOT NULL DEFAULT false`) — safe, existing users default to unverified
2. **Important**: Existing users will be locked out at login after this deploy. Either:
   - Backfill: `UPDATE users SET email_verified = true` for all existing users before enabling the login guard, OR
   - Deploy the login guard in a second release after backfill
3. Deploy application with new env vars configured
4. Start worker goroutine (part of app startup in `main.go`)

**Rollback**: Run migration 000003 down (`ALTER TABLE users DROP COLUMN email_verified`), redeploy previous binary.

## Open Questions

- Should existing users be auto-verified on migration (backfill) or notified to re-verify? → Recommend backfill to avoid locking out all current users.
- Should the resend endpoint be rate-limited (e.g., max 3 per hour per email)? → Deferred to a future change.
