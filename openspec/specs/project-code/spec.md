## ADDED Requirements

### Requirement: Project has a user-defined code
A project SHALL have a `code` field: a 2–10 character uppercase alphabetic string, required at creation time, unique within the organization.

#### Scenario: Valid code accepted
- **WHEN** a user creates a project with `code: "EXF"` (uppercase, 2–10 chars, alpha only)
- **THEN** the project is created and `code` is stored and returned in the response

#### Scenario: Code too short rejected
- **WHEN** a user creates a project with `code: "A"` (1 character)
- **THEN** the API returns 422 Unprocessable Entity

#### Scenario: Code too long rejected
- **WHEN** a user creates a project with `code: "ABCDEFGHIJK"` (11 characters)
- **THEN** the API returns 422 Unprocessable Entity

#### Scenario: Lowercase code rejected
- **WHEN** a user creates a project with `code: "exf"` or `code: "Exf"`
- **THEN** the API returns 422 Unprocessable Entity with a message indicating code must be uppercase

#### Scenario: Non-alpha code rejected
- **WHEN** a user creates a project with `code: "EX1"` or `code: "EX-F"`
- **THEN** the API returns 422 Unprocessable Entity

#### Scenario: Duplicate code within same org rejected
- **WHEN** a user creates a second project in the same organization with the same `code`
- **THEN** the API returns 409 Conflict or 422 Unprocessable Entity

#### Scenario: Same code in different orgs allowed
- **WHEN** two projects in different organizations both use `code: "EXF"`
- **THEN** both are created successfully

#### Scenario: Code is returned in project responses
- **WHEN** a project is fetched or listed
- **THEN** the `code` field is included in the response
