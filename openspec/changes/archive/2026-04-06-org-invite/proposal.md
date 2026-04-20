## Why

There is currently no way to invite users to an organization — members must be added directly via `POST /organizations/{orgId}/members`, which requires knowing the user's ID upfront. An invite-by-email flow lets org admins invite registered users naturally and gives invitees a chance to explicitly accept before being added.

## What Changes

- New `POST /api/v1/organizations/{orgId}/invite` endpoint — sends an invite email to a registered user
- New `POST /api/v1/organizations/{orgId}/invite/accept` endpoint — accepts an invite using a token
- New `org_invites` table in PostgreSQL with a unique partial index preventing duplicate pending invites
- New `send_invite_email` job type added to `workerlib`
- New `OrgName` field added to `workerlib.Job` struct (used by invite email)
- New `mailerlib.SendInviteEmail` function

## Capabilities

### New Capabilities
- `org-invite`: Send and accept organization invitations by email for registered users

### Modified Capabilities
- `mail-queue`: New job type `send_invite_email` added; `Job` struct gains `OrgName` field

## Impact

- **API**: Two new protected endpoints under `/api/v1/organizations/{orgId}/`
- **Database**: New `org_invites` table + migration; no changes to existing tables
- **`pkg/workerlib`**: New job type constant, new field on `Job`, new dispatch case
- **`pkg/mailerlib`**: New `SendInviteEmail` function
- **Auth**: Send requires `OrgPermissionOrgUpdate`; accept requires valid JWT only
