## Context

Members can currently be added to an org directly via `POST /organizations/{orgId}/members`. The invite system introduces a two-step flow: an admin sends an invite, the invitee explicitly accepts it. The stack is Go + fasthttp, PostgreSQL via SQLC, Redis for the mail queue, and a background worker in `pkg/workerlib` for async email delivery. Email verification already uses this pattern as a reference.

## Goals / Non-Goals

**Goals:**
- Invite registered users by email to an org
- Invitee must explicitly accept (not auto-added)
- Prevent duplicate pending invites for the same user/org pair
- Invite expires after 3 days
- Emails sent asynchronously via existing worker

**Non-Goals:**
- Inviting unregistered users (not supported — user must exist)
- Invite revocation endpoint (can be added later)
- Listing pending invites (future work)
- Re-sending an invite (inviter can revoke and re-invite later)

## Decisions

**1. Postgres for invite storage, not Redis**

Invites have richer semantics than email verification tokens: they need status tracking (`pending` / `accepted`), relational integrity (FK to org, user, role), and future queryability (list pending invites). Redis TTL-only storage can't support these. Expiry is handled via `expires_at` column checked at accept time — no background cleanup job needed.

**2. Partial unique index instead of application-level check**

```sql
CREATE UNIQUE INDEX org_invites_pending_unique
    ON org_invites(org_id, user_id)
    WHERE status = 'pending';
```

This prevents race conditions and keeps duplicate-invite enforcement at the DB level. A `409 Conflict` is returned when the constraint is violated.

**3. `invited_by` stored on invite**

Stored for audit purposes. Not exposed in API responses for now but available for future admin views.

**4. Token stored only in Postgres**

Unlike email verification (which stores token → userID in Redis for fast lookup), invite tokens are looked up directly from the `org_invites` table. The table is small and the token column is unique-indexed, so this is fast without Redis involvement.

**5. `OrgName` field added to `workerlib.Job`**

The invite email needs to display the org name. Rather than adding a generic `Data map[string]string`, we add a typed `OrgName string` field to `Job`. This is simpler now; if job payloads grow further, migrate to a generic extras map at that point.

**6. Accept endpoint requires the invitee to be authenticated**

Since only registered users can be invited, the accept flow assumes the invitee is logged in. The endpoint verifies `auth_user.id == invite.user_id` — prevents one user from accepting another's invite by guessing the token.

## Risks / Trade-offs

- **Expired invites accumulate** → rows with `status='pending'` and `expires_at < now()` are never cleaned. Mitigated by checking `expires_at` at accept time and returning 410. A periodic cleanup job can be added later if the table grows large.
- **Token in email link** → if email is forwarded, the link is usable by anyone who has it. Mitigated by checking that the accepting user's ID matches the invite's `user_id`.
- **No revocation endpoint** → an inviter cannot cancel an invite once sent. Acceptable for now; can be added as follow-up.

## Migration Plan

1. Write and run SQL migration adding `org_invites` table and index
2. Add SQLC queries, regenerate
3. Extend `workerlib.Job` and `dispatch()`
4. Add `mailerlib.SendInviteEmail`
5. Implement and register both endpoints
6. Deploy — additive only, no existing table changes, no rollback concerns
