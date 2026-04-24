package tasks

import (
	"encoding/json"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
)

func taskResponse(t db.Task) schemas.TaskResponse {
	return schemas.TaskResponse{
		ID:          t.ID,
		Sprint:      t.Sprint,
		Title:       t.Title,
		Status:      t.Status,
		Description: schemas.TruncateDesc(t.Description),
		CreatedBy:   t.CreatedBy,
		TagID:       t.TagID,
		Assignees:   []schemas.TaskUserResponse{},
	}
}

func unmarshalAssignees(raw interface{}) []schemas.TaskUserResponse {
	if raw == nil {
		return []schemas.TaskUserResponse{}
	}
	var b []byte
	switch v := raw.(type) {
	case []byte:
		b = v
	default:
		var err error
		b, err = json.Marshal(v)
		if err != nil {
			return []schemas.TaskUserResponse{}
		}
	}
	var out []schemas.TaskUserResponse
	if err := json.Unmarshal(b, &out); err != nil {
		return []schemas.TaskUserResponse{}
	}
	return out
}

func taskRowResponse(t db.ListMyTasksRow) schemas.TaskResponse {
	return schemas.TaskResponse{
		ID:          t.ID,
		Sprint:      t.Sprint,
		Title:       t.Title,
		Status:      t.Status,
		Description: schemas.TruncateDesc(t.Description),
		CreatedBy:   t.CreatedBy,
		TagID:       t.TagID,
		Assignees:   unmarshalAssignees(t.Assignees),
	}
}
