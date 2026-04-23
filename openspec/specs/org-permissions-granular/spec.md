# org-permissions-granular Specification

## Purpose
TBD - created by archiving change granular-org-permissions. Update Purpose after archive.
## Requirements
### Requirement: Organization roles store permissions across three domains
The system SHALL store org-level, member-management, and role-management permissions as separate typed arrays on each `organization_role` record:
- `org_permissions org_permission[]`
- `members_permissions org_members_permission[]`
- `roles_permissions org_roles_permission[]`

#### Scenario: Role created with permissions across all domains
- **WHEN** an organization role is created with org, member, and role permissions
- **THEN** each permission set is stored in its respective typed column

### Requirement: Organization endpoints enforce domain-specific permissions
Each organization endpoint SHALL require the permission that matches its domain:

| Endpoint | Required Permission |
|---|---|
| `PUT /organizations/:id` | `org:update` |
| `DELETE /organizations/:id` | `org:delete` |
| `POST /organizations/invite` | `members:invite` |
| `POST /organizations/:id/members` | `members:invite` |
| `PATCH /organizations/:id/members/:mid` | `members:update` |
| `DELETE /organizations/:id/members/:mid` | `members:delete` |
| `GET /organizations/:id/members` | org membership |
| `GET /organizations/:id/roles` | org membership |
| `POST /organizations/:id/roles` | `roles:create` |

#### Scenario: User with members:invite can send invite
- **WHEN** a user whose role has `members:invite` calls `POST /organizations/invite`
- **THEN** the system returns HTTP 200

#### Scenario: User without members:invite cannot send invite
- **WHEN** a user whose role does NOT have `members:invite` calls `POST /organizations/invite`
- **THEN** the system returns HTTP 403

#### Scenario: User with members:update can update a member
- **WHEN** a user whose role has `members:update` calls `PATCH /organizations/:id/members/:mid`
- **THEN** the system returns HTTP 200

#### Scenario: User with members:delete can remove a member
- **WHEN** a user whose role has `members:delete` calls `DELETE /organizations/:id/members/:mid`
- **THEN** the system returns HTTP 200

#### Scenario: User with roles:create can create a role
- **WHEN** a user whose role has `roles:create` calls `POST /organizations/:id/roles`
- **THEN** the system returns HTTP 200 or 201

#### Scenario: Any org member can list roles
- **WHEN** an authenticated member of the org calls `GET /organizations/:id/roles`
- **THEN** the system returns HTTP 200

### Requirement: Admin role bootstrapped with all permissions on org creation
The system SHALL create the default admin role with all values from all three permission enums when a new organization is created.

#### Scenario: New organization admin role has all permissions
- **WHEN** a user creates a new organization
- **THEN** the auto-created admin role has `org_permissions = [org:read, org:update, org:delete, org:statistics]`, `members_permissions = [members:invite, members:update, members:delete]`, `roles_permissions = [roles:create, roles:update, roles:delete]`

