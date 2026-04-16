package tasks

import (
	"context"
	"net/http"
	"task-manager/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

// taskPermResult holds the result of a permission check.
type taskPermResult struct {
	Allowed    bool
	StatusCode int
	Code       string
	Message    string
}

// checkTaskPerm checks if callerID is allowed to perform an action requiring perm on a task.
// If the task has no sprint, only the task creator is allowed.
// If the task has a sprint, the caller must have the required TaskPermission in the sprint's project.
func checkTaskPerm(ctx context.Context, q *db.Queries, task db.Task, callerID pgtype.UUID, perm db.TaskPermission) taskPermResult {
	if !task.Sprint.Valid {
		if task.CreatedBy != callerID {
			return taskPermResult{false, http.StatusForbidden, "forbidden", "Only the task creator can perform this action on a standalone task"}
		}
		return taskPermResult{Allowed: true}
	}

	sprint, err := q.GetSprintByID(ctx, task.Sprint)
	if err != nil {
		return taskPermResult{false, http.StatusInternalServerError, "internal-error", "Internal server error"}
	}

	member, err := q.GetProjectMember(ctx, db.GetProjectMemberParams{
		Project: sprint.Project,
		User:    callerID,
	})
	if err != nil {
		return taskPermResult{false, http.StatusForbidden, "forbidden", "Not a project member"}
	}

	role, err := q.GetProjectRoleByID(ctx, member.Role)
	if err != nil {
		return taskPermResult{false, http.StatusInternalServerError, "internal-error", "Internal server error"}
	}

	for _, p := range role.TaskPermissions {
		if p == perm {
			return taskPermResult{Allowed: true}
		}
	}
	return taskPermResult{false, http.StatusForbidden, "forbidden", "Insufficient permissions"}
}

// checkTaskRead checks if callerID can read a task.
// Allowed: creator, any assignee, or project member with task:read (if sprint).
func checkTaskRead(ctx context.Context, q *db.Queries, task db.Task, callerID pgtype.UUID) taskPermResult {
	// Creator always allowed
	if task.CreatedBy == callerID {
		return taskPermResult{Allowed: true}
	}

	if !task.Sprint.Valid {
		// Standalone task: check if caller is an assignee
		assignees, err := q.ListTaskAssignees(ctx, task.ID)
		if err == nil {
			for _, a := range assignees {
				if a.ID == callerID {
					return taskPermResult{Allowed: true}
				}
			}
		}
		return taskPermResult{false, http.StatusForbidden, "forbidden", "Access denied"}
	}

	// Sprint task: check project membership with task:read
	return checkTaskPerm(ctx, q, task, callerID, db.TaskPermissionTaskRead)
}
