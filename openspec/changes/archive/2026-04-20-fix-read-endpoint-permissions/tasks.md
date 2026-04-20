## 1. Middleware Updates

- [x] 1.1 Update ListMembersEndpoint middleware to use `OrgMembersPermissionMembersRead` instead of `OrgPermissionOrgRead`
- [x] 1.2 Update ListRolesEndpoint middleware to use `OrgRolesPermissionRolesRead` instead of `OrgPermissionOrgRead`
- [x] 1.3 Update GetOrgMeEndpoint middleware to only require organization membership (remove permission check)

## 2. Testing and Verification

- [x] 2.1 Verify ListMembersEndpoint allows users with `members:read` permission
- [x] 2.2 Verify ListMembersEndpoint denies users without `members:read` permission
- [x] 2.3 Verify ListRolesEndpoint allows users with `roles:read` permission
- [x] 2.4 Verify ListRolesEndpoint denies users without `roles:read` permission
- [x] 2.5 Verify GetOrgMeEndpoint allows any organization member regardless of permission
- [x] 2.6 Verify GetOrgMeEndpoint denies non-members
- [x] 2.7 Test user with `project:read` + `task:read` can access all three endpoints

## 3. Edge Cases

- [x] 3.1 Verify sprints endpoint (`/organizations/{orgId}/projects/{projectId}/sprints`) works with `project:read`
- [x] 3.2 Verify tasks endpoint works with `task:read` permission
- [x] 3.3 Confirm no regressions in existing permission checks
