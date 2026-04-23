# user-me Specification

## Purpose
TBD - created by archiving change get-user-me. Update Purpose after archive.
## Requirements
### Requirement: Get own user profile
The system SHALL expose `GET /api/v1/users/me` which returns the authenticated user's profile.

The endpoint SHALL require a valid JWT (via `access_token` cookie or `Authorization: Bearer` header).

The response body SHALL have the shape:
```json
{
  "id": "<uuid string>",
  "name": "<string>",
  "email": "<string>",
  "created_at": "<RFC3339 timestamp>"
}
```

The response SHALL NOT include `hashed_password` or `email_verified`.

#### Scenario: Authenticated user retrieves their profile
- **WHEN** a request is made to `GET /api/v1/users/me` with a valid access token
- **THEN** the system returns HTTP 200 with `{ id, name, email, created_at }` matching the token's user

#### Scenario: Unauthenticated request is rejected
- **WHEN** a request is made to `GET /api/v1/users/me` without an access token
- **THEN** the system returns HTTP 401

#### Scenario: Expired token is rejected
- **WHEN** a request is made with an expired access token
- **THEN** the system returns HTTP 403

#### Scenario: User not found in database
- **WHEN** the token is valid but the corresponding user no longer exists in the database
- **THEN** the system returns HTTP 404

