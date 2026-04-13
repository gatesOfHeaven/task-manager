package middleware

import (
	"context"
	"errors"
	"fmt"
	"task-manager/internal/db"
	"task-manager/pkg/authlib"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/valyala/fasthttp"
)

// RequireAnyProjectPermission passes if the caller has at least one of the given permissions.
func RequireAnyProjectPermission(perms ...db.ProjectPermission) func(*fasthttp.RequestCtx) bool {
	return func(ctx *fasthttp.RequestCtx) bool {
		member, role, ok := checkProjectMember(ctx)
		_ = member
		if !ok {
			return false
		}
		for _, rolePerm := range role.Permissions {
			for _, want := range perms {
				if rolePerm == want {
					return true
				}
			}
		}
		httplib.ErrForbidden("Insufficient permissions").Send(ctx)
		return false
	}
}

// RequireProjectPermission returns a middleware that checks the caller has a specific project permission.
func RequireProjectPermission(perm db.ProjectPermission) func(*fasthttp.RequestCtx) bool {
	return func(ctx *fasthttp.RequestCtx) bool {
		_, role, ok := checkProjectMember(ctx)
		if !ok {
			return false
		}
		for _, p := range role.Permissions {
			if p == perm {
				return true
			}
		}
		httplib.ErrForbidden("Insufficient permissions").Send(ctx)
		return false
	}
}

// RequireTaskPermission returns a middleware that checks the caller has a specific task permission.
func RequireTaskPermission(perm db.TaskPermission) func(*fasthttp.RequestCtx) bool {
	return func(ctx *fasthttp.RequestCtx) bool {
		_, role, ok := checkProjectMember(ctx)
		if !ok {
			return false
		}
		for _, p := range role.TaskPermissions {
			if p == perm {
				return true
			}
		}
		httplib.ErrForbidden("Insufficient permissions").Send(ctx)
		return false
	}
}

// RequireAnyTaskPermission passes if the caller has at least one of the given task permissions.
func RequireAnyTaskPermission(perms ...db.TaskPermission) func(*fasthttp.RequestCtx) bool {
	return func(ctx *fasthttp.RequestCtx) bool {
		_, role, ok := checkProjectMember(ctx)
		if !ok {
			return false
		}
		for _, rolePerm := range role.TaskPermissions {
			for _, want := range perms {
				if rolePerm == want {
					return true
				}
			}
		}
		httplib.ErrForbidden("Insufficient permissions").Send(ctx)
		return false
	}
}

// checkProjectMember resolves project + user from context and returns the member and role records.
func checkProjectMember(ctx *fasthttp.RequestCtx) (db.ProjectMember, db.ProjectRole, bool) {
	authUser, ok := ctx.UserValue("auth_user").(*authlib.AuthUser)
	if !ok || authUser == nil {
		httplib.ErrUnauthorized("Unauthorized").Send(ctx)
		return db.ProjectMember{}, db.ProjectRole{}, false
	}

	projectIDStr := fmt.Sprintf("%v", ctx.UserValue("projectId"))
	var projectID pgtype.UUID
	if err := projectID.Scan(projectIDStr); err != nil {
		httplib.ErrNotFound("Project not found").Send(ctx)
		return db.ProjectMember{}, db.ProjectRole{}, false
	}

	var userID pgtype.UUID
	if err := userID.Scan(authUser.ID); err != nil {
		httplib.ErrUnauthorized("Unauthorized").Send(ctx)
		return db.ProjectMember{}, db.ProjectRole{}, false
	}

	q := db.New(dblib.DbCtx)

	if _, err := q.GetProjectByID(context.Background(), projectID); err != nil {
		httplib.ErrNotFound("Project not found").Send(ctx)
		return db.ProjectMember{}, db.ProjectRole{}, false
	}

	member, err := q.GetProjectMember(context.Background(), db.GetProjectMemberParams{
		Project: projectID,
		User:    userID,
	})
	if err != nil {
		httplib.ErrForbidden("Not a project member").Send(ctx)
		return db.ProjectMember{}, db.ProjectRole{}, false
	}

	role, err := q.GetProjectRoleByID(context.Background(), member.Role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httplib.ErrForbidden("Role not found").Send(ctx)
		} else {
			httplib.ErrInternal().Send(ctx)
		}
		return db.ProjectMember{}, db.ProjectRole{}, false
	}

	return member, role, true
}
