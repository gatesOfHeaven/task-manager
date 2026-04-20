## ADDED Requirements

### Requirement: Send organization invite
The system SHALL allow a user with `OrgPermissionOrgUpdate` to invite a registered user to an organization by email. The invited user SHALL receive an email with an acceptance link containing the token.

#### Scenario: Successful invite
- **WHEN** an authorized user sends `POST /organizations/{orgId}/invite` with a valid `email` and `role_id`
- **THEN** the system creates a pending invite expiring in 3 days, enqueues an invite email, and returns HTTP 201

#### Scenario: Invited user not found
- **WHEN** the `email` in the request does not match any registered user
- **THEN** the system returns HTTP 404

#### Scenario: User is already an org member
- **WHEN** the invited user is already an active member of the organization
- **THEN** the system returns HTTP 409

#### Scenario: Pending invite already exists
- **WHEN** a pending invite already exists for the same user and organization
- **THEN** the system returns HTTP 409

#### Scenario: Unauthorized invite attempt
- **WHEN** the requesting user does not have `OrgPermissionOrgUpdate`
- **THEN** the system returns HTTP 403

### Requirement: Accept organization invite
The system SHALL allow an authenticated user to accept a pending, non-expired invite using its token, resulting in them being added as an org member.

#### Scenario: Successful accept
- **WHEN** an authenticated user sends `POST /organizations/{orgId}/invite/accept` with a valid token belonging to their user account
- **THEN** the system creates an org_member record, marks the invite as accepted, and returns HTTP 200

#### Scenario: Token not found
- **WHEN** the token does not match any invite
- **THEN** the system returns HTTP 404

#### Scenario: Token belongs to a different user
- **WHEN** the authenticated user's ID does not match the invite's user_id
- **THEN** the system returns HTTP 403

#### Scenario: Invite already accepted
- **WHEN** the invite's status is already `accepted`
- **THEN** the system returns HTTP 409

#### Scenario: Invite expired
- **WHEN** the invite's `expires_at` is in the past and status is still `pending`
- **THEN** the system returns HTTP 410 Gone

#### Scenario: Org ID mismatch
- **WHEN** the `orgId` path param does not match the invite's `org_id`
- **THEN** the system returns HTTP 400
