# Tasks: task-short-id-and-status-update

- [x] Create DB migration 000014_task_short_id (up/down) adding code+task_counter to projects and task_number to tasks
- [x] Update SQL queries: add code to CreateProject, add IncrementProjectTaskCounter, update CreateTask to include task_number
- [x] Manually update generated DB code (models.go, projects.sql.go, tasks.sql.go) to reflect new columns
- [x] Update project schemas: add code to CreateProjectBody and ProjectResponse
- [x] Update task schemas: add shortId to TaskResponse and TaskDetailResponse; add UpdateSprintTaskStatusBody
- [x] Update CreateProject endpoint: validate code (2-10 uppercase alpha, unique-per-org error handling), pass to DB
- [x] Update CreateSprintTask endpoint: wrap in transaction with IncrementProjectTaskCounter, include shortId in response
- [x] Update sprint task list/get/update responses to include shortId
- [x] Create UpdateSprintTaskStatus endpoint (PATCH .../tasks/{taskId}/status) with ownership permission check
- [x] Register UpdateSprintTaskStatus endpoint in base.go
