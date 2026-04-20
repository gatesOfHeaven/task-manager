## 1. Data Layer

- [x] 1.1 Add `CheckSprintOverlap` query to `.sql/queries/sprints.sql` (params: projectID, excludeSprintID, startDate, endDate; returns count)
- [x] 1.2 Run `make sqlc` to regenerate `internal/db/sprints.sql.go`

## 2. Resource Schemas

- [x] 2.1 Create `internal/resources/schemas/sprint.go` with `CreateSprintBody`, `UpdateSprintBody`, and `SprintResponse` structs

## 3. Endpoints

- [x] 3.1 Create `internal/endpoints/projects/sprints/create.go` — POST, validate `start_date < end_date`, check overlap, call `CreateSprint`
- [x] 3.2 Create `internal/endpoints/projects/sprints/list.go` — GET, support `?active=true` query param, call `ListSprintsByProject` or `ListActiveSprintsByProject`
- [x] 3.3 Create `internal/endpoints/projects/sprints/get.go` — GET by ID, validate sprint belongs to project, call `GetSprintByID`
- [x] 3.4 Create `internal/endpoints/projects/sprints/update.go` — PUT, validate `start_date < end_date`, check overlap excluding self, call `UpdateSprint`
- [x] 3.5 Create `internal/endpoints/projects/sprints/delete.go` — DELETE, validate sprint belongs to project, call `DeleteSprint`

## 4. Router Registration

- [x] 4.1 Wire all 5 sprint endpoints in `internal/endpoints/base.go` with appropriate permission middleware (`ProjectPermissionProjectRead` for list/get, `ProjectPermissionProjectManageSprints` for create/update/delete)

## 5. Verification

- [x] 5.1 Run `go build ./...` and confirm no compilation errors
