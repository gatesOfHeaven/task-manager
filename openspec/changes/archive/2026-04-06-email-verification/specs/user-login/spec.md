## MODIFIED Requirements

### Requirement: Login blocked for unverified users
After validating credentials, the system SHALL check `email_verified`. If `false`, it SHALL return 403 with code `email-not-verified` and SHALL NOT issue any tokens.

#### Scenario: Unverified user cannot log in
- **WHEN** `POST /api/v1/auth/login` is called with valid credentials for a user with `email_verified = false`
- **THEN** the response status is 403 with code `email-not-verified`
- **AND** no access or refresh token is returned

#### Scenario: Verified user can log in normally
- **WHEN** `POST /api/v1/auth/login` is called with valid credentials for a user with `email_verified = true`
- **THEN** the response status is 200
- **AND** access and refresh tokens are returned

#### Scenario: Wrong password still rejected before verification check
- **WHEN** `POST /api/v1/auth/login` is called with an incorrect password
- **THEN** the response status is 401 regardless of `email_verified` state
