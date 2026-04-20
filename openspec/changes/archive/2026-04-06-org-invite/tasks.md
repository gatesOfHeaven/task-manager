## 1. Database Migration

- [x] 1.1 Create `.sql/migrations/000004_add_org_invites.up.sql` — CREATE TABLE `org_invites` (id UUID PK, org_id UUID FK organizations, user_id UUID FK users, role_id UUID FK organization_roles, invited_by UUID FK users, token TEXT UNIQUE NOT NULL, status TEXT NOT NULL DEFAULT 'pending', expires_at TIMESTAMPTZ NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now())
- [x] 1.2 Create `.sql/migrations/000004_add_org_invites.down.sql` — DROP TABLE org_invites
- [x] 1.3 Add partial unique index to up migration: `CREATE UNIQUE INDEX org_invites_pending_unique ON org_invites(org_id, user_id) WHERE status = 'pending'`

## 2. SQLC Queries

- [x] 2.1 Create `.sql/queries/org_invites.sql` with queries: `CreateOrgInvite :one`, `GetOrgInviteByToken :one`, `UpdateOrgInviteStatus :one`, `GetOrganizationMemberByUser :one` (check existing membership — verify query doesn't already exist in organization_members.sql)
- [x] 2.2 Run `sqlc generate` to produce `internal/db/org_invites.sql.go`

## 3. Worker: New Job Type

- [x] 3.1 Add `JobTypeSendInviteEmail = "send_invite_email"` constant to `pkg/workerlib/jobs.go`
- [x] 3.2 Add `OrgName string` field to the `Job` struct in `pkg/workerlib/jobs.go`
- [x] 3.3 Add `handleSendInviteEmail` function and its `case` in `dispatch()` in `pkg/workerlib/worker.go` — calls `mailerlib.SendInviteEmail(job.Email, job.Name, job.OrgName, inviteURL)` where inviteURL = `{APP_URL}/invite/accept?token={token}`

## 4. Mailer: Invite Email

- [x] 4.1 Add `SendInviteEmail(to, name, orgName, inviteURL string) error` to `pkg/mailerlib/client.go` — follow the same gomail pattern as `SendVerificationEmail`; subject: "You've been invited to join {orgName}"; include inviteURL in body; link expires in 3 days

## 5. Schemas

- [x] 5.1 Add `InviteBody` struct to `internal/resources/schemas/organization.go`: `Email string \`json:"email" validate:"required,email"\``, `RoleID string \`json:"role_id" validate:"required"\``
- [x] 5.2 Add `AcceptInviteBody` struct: `Token string \`json:"token" validate:"required"\``

## 6. Send Invite Endpoint

- [x] 6.1 Create `internal/endpoints/organizations/invite.go` — implement `SendInviteEndpoint`: `POST /api/v1/organizations/{orgId}/invite`
- [x] 6.2 In handler: parse orgId path param, look up user by email (`GetUserByEmail`) → 404 if not found
- [x] 6.3 Check user not already an org member (`GetOrganizationMember`) → 409 if found
- [x] 6.4 Generate 32-byte hex token (`crypto/rand`), set `expires_at = now() + 72h`
- [x] 6.5 `CreateOrgInvite` — on unique constraint violation return 409; fetch org name for the email job
- [x] 6.6 Enqueue `send_invite_email` job to Redis mail queue with email, name, orgName, token

## 7. Accept Invite Endpoint

- [x] 7.1 Create `internal/endpoints/organizations/invite_accept.go` — implement `AcceptInviteEndpoint`: `POST /api/v1/organizations/{orgId}/invite/accept`
- [x] 7.2 In handler: `GetOrgInviteByToken` → 404 if not found
- [x] 7.3 Check `invite.OrgID == orgId` path param → 400 if mismatch
- [x] 7.4 Check `invite.UserID == auth_user.id` → 403 if mismatch
- [x] 7.5 Check `invite.Status == "pending"` → 409 if already accepted/revoked
- [x] 7.6 Check `invite.ExpiresAt > now()` → 410 if expired
- [x] 7.7 `CreateOrganizationMember` with invite's org_id, user_id, role_id, status=active
- [x] 7.8 `UpdateOrgInviteStatus` to `accepted`; return 200

## 8. Router Registration

- [x] 8.1 Register `SendInviteEndpoint{}` in `internal/endpoints/base.go` with `RequireAuth` + `RequireOrgPermission(OrgPermissionOrgUpdate)`
- [x] 8.2 Register `AcceptInviteEndpoint{}` with `RequireAuth` only

## 9. Verify

- [x] 9.1 Run `go build ./...` — confirm no compilation errors
- [x] 9.2 Run migration and manually test: invite a registered user, accept the invite, verify org_member row created and invite status = accepted
- [x] 9.3 Verify 409 on duplicate pending invite, 404 on unknown email, 403 on wrong user accepting, 410 on expired invite
