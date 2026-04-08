-- name: CreateOrgInvite :one
INSERT INTO org_invites (org_id, user_id, role_id, invited_by, token, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetOrgInviteByToken :one
SELECT * FROM org_invites
WHERE token = $1;

-- name: UpdateOrgInviteStatus :one
UPDATE org_invites
SET status = $2
WHERE id = $1
RETURNING *;
