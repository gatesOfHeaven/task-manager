## ADDED Requirements

### Requirement: Search users by email prefix
The system SHALL provide a `GET /users?email=<prefix>` endpoint that returns up to 10 verified users whose email starts with the given prefix, accessible to any authenticated user.

#### Scenario: Successful prefix search
- **WHEN** an authenticated user sends `GET /users?email=john`
- **THEN** the system returns HTTP 200 with a JSON array of up to 10 users (fields: id, name, email) whose email starts with `john` (case-insensitive)

#### Scenario: Case-insensitive matching
- **WHEN** an authenticated user sends `GET /users?email=JOHN`
- **THEN** the system returns the same results as querying `john`

#### Scenario: Empty email param returns empty list
- **WHEN** an authenticated user sends `GET /users?email=` or `GET /users` (no email param)
- **THEN** the system returns HTTP 200 with an empty JSON array

#### Scenario: No matching users
- **WHEN** an authenticated user sends `GET /users?email=zzznomatch`
- **THEN** the system returns HTTP 200 with an empty JSON array

#### Scenario: Results capped at 10
- **WHEN** more than 10 users match the prefix
- **THEN** the system returns exactly 10 results

#### Scenario: Unverified users excluded
- **WHEN** a user with a matching email has not verified their email
- **THEN** that user SHALL NOT appear in the results

### Requirement: Authentication required
The endpoint SHALL reject unauthenticated requests.

#### Scenario: Missing or invalid JWT
- **WHEN** a request is made to `GET /users?email=john` without a valid JWT
- **THEN** the system returns HTTP 401
