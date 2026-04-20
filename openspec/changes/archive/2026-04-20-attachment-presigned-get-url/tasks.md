## 1. Schema

- [x] 1.1 Add `URL string` field with `json:"url"` to `AttachmentResponse` in `internal/resources/schemas/task.go`

## 2. Sprint Task Attachment List

- [x] 2.1 In `internal/endpoints/projects/sprints/tasks/attachments/list.go`, import `context`, `time`, `task-manager/pkg/envlib`, and `task-manager/pkg/storagelib`
- [x] 2.2 In the response loop, call `storagelib.PresignClient.PresignedGetObject(context.Background(), envlib.MinioConfig.Bucket(), a.MinioKey, time.Hour, nil)` for each attachment; return 500 on error
- [x] 2.3 Populate `response[i].URL` with the presigned URL string

## 3. Personal Task Attachment List

- [x] 3.1 Apply the same changes to `internal/endpoints/users/tasks/attachments/list.go`
