## Why

Clients need a way to check what the authenticated user can do within a specific project without fetching the full member list. This mirrors the existing `GET /organizations/{orgId}/me` pattern and enables UIs to show or hide actions based on the caller's project-level permissions.

## What Changes

- New `GET /api/v1/organizations/{orgId}/projects/{projectId}/me` endpoint that returns the caller's role name, project permissions, and task permissions within the specified project.
- New `ProjectMemberMeResponse` schema added to the project schemas file.

## Capabilities

### New Capabilities
- `project-member-me`: Expose the authenticated user's role and permissions within a specific project via a dedicated `/me` endpoint.

### Modified Capabilities

## Impact

- `internal/endpoints/projects/` — new handler file `me.go`
- `internal/resources/schemas/project.go` — new response schema
- Router registration (wherever project endpoints are mounted)
- No database migrations required; uses existing `GetProjectMember` + `GetProjectRoleByID` queries
