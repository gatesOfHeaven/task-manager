package statuses

import (
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
)

func statusResponse(s db.Status) schemas.StatusResponse {
	return schemas.StatusResponse{
		ID:           s.ID,
		Organization: s.Organization,
		CreatedBy:    s.CreatedBy,
		IsDefault:    s.IsDefault,
		Name:         s.Name,
		Description:  s.Description,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
	}
}
