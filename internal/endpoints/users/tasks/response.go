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
		Parent:      t.Parent,
		Title:       t.Title,
		Status:      t.Status,
		Description: t.Description,
		CreatedBy:   t.CreatedBy,
		TagID:       t.TagID,
		StartDate:   t.StartDate,
		EndDate:     t.EndDate,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
		Assignees:   []schemas.AssigneeResponse{},
	}
}

func unmarshalAssignees(raw interface{}) []schemas.AssigneeResponse {
	if raw == nil {
		return []schemas.AssigneeResponse{}
	}
	b, ok := raw.([]byte)
	if !ok {
		return []schemas.AssigneeResponse{}
	}
	var out []schemas.AssigneeResponse
	if err := json.Unmarshal(b, &out); err != nil {
		return []schemas.AssigneeResponse{}
	}
	return out
}

func taskRowResponse(t db.ListMyTasksRow) schemas.TaskResponse {
	return schemas.TaskResponse{
		ID:          t.ID,
		Sprint:      t.Sprint,
		Parent:      t.Parent,
		Title:       t.Title,
		Status:      t.Status,
		Description: t.Description,
		CreatedBy:   t.CreatedBy,
		TagID:       t.TagID,
		StartDate:   t.StartDate,
		EndDate:     t.EndDate,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
		Assignees:   unmarshalAssignees(t.Assignees),
	}
}
