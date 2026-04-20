## ADDED Requirements

### Requirement: Token generated and stored on registration
After a user registers, the system SHALL generate a cryptographically random 64-character hex token, store it in Redis under `email_verify:{token}` (value: user UUID) and `email_verify_user:{user_id}` (value: token), both with a 24-hour TTL.

#### Scenario: Token stored after registration
- **WHEN** a user successfully registers
- **THEN** Redis contains `email_verify:{token}` → user_id with TTL ≤ 86400s
- **AND** Redis contains `email_verify_user:{user_id}` → token with TTL ≤ 86400s

### Requirement: Verification email enqueued on registration
After storing the token, the system SHALL push a `send_verification_email` job onto the Redis list `mail_queue` containing the user's id, email, name, token, and attempt count of 0.

#### Scenario: Job enqueued after registration
- **WHEN** a user successfully registers
- **THEN** `mail_queue` contains a job with type `send_verification_email` and attempt `0`

### Requirement: Email verified via token endpoint
The system SHALL expose `GET /api/v1/auth/verify-email?token={token}`. When called with a valid token, it SHALL set `email_verified = true` on the corresponding user and delete both Redis keys.

#### Scenario: Valid token verifies user
- **WHEN** `GET /api/v1/auth/verify-email?token={validToken}` is called
- **THEN** the response status is 200
- **AND** `users.email_verified` is `true` for that user
- **AND** both Redis keys for that token are deleted

#### Scenario: Invalid or expired token
- **WHEN** `GET /api/v1/auth/verify-email?token={unknownOrExpiredToken}` is called
- **THEN** the response status is 400 with code `token-invalid`

### Requirement: Resend verification email
The system SHALL expose `POST /api/v1/auth/resend-verification` accepting `{ "email": "..." }`. It SHALL revoke the existing token (if any), generate a new token, store it in Redis, and enqueue a new mail job.

#### Scenario: Resend for unverified user
- **WHEN** `POST /api/v1/auth/resend-verification` is called with a valid unverified email
- **THEN** the response status is 200
- **AND** any previous `email_verify:{oldToken}` key is deleted
- **AND** new Redis keys are created with a fresh 24-hour TTL
- **AND** a new job is enqueued on `mail_queue`

#### Scenario: Resend for already-verified user
- **WHEN** `POST /api/v1/auth/resend-verification` is called for a user with `email_verified = true`
- **THEN** the response status is 400 with code `already-verified`

#### Scenario: Resend for unknown email
- **WHEN** `POST /api/v1/auth/resend-verification` is called with an email not in the system
- **THEN** the response status is 404
