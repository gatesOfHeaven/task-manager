## MODIFIED Requirements

### Requirement: User registration creates unverified account
The system SHALL create a new user with `email_verified = false` and SHALL enqueue a verification email job after successful creation. The registration response SHALL reflect the unverified state.

#### Scenario: Successful registration returns unverified user
- **WHEN** `POST /api/v1/auth/register` is called with valid name, email, and password
- **THEN** the response status is 201
- **AND** the created user has `email_verified = false` in the database
- **AND** a verification email job is enqueued in `mail_queue`

#### Scenario: Duplicate email still rejected
- **WHEN** `POST /api/v1/auth/register` is called with an email that already exists
- **THEN** the response status is 409 with code `conflict`
