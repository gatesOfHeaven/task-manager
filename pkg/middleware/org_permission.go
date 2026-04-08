package middleware

import (
	"context"
	"fmt"
	"task-manager/internal/db"
	"task-manager/pkg/authlib"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/valyala/fasthttp"
)

// RequireOrgMembership verifies the caller is an active member of the org (any role).
func RequireOrgMembership(ctx *fasthttp.RequestCtx) bool {
	_, ok := checkOrgMember(ctx)
	return ok
}

// RequireAnyOrgPermission returns a middleware that passes if the caller has at least one of the given permissions.
func RequireAnyOrgPermission(perms ...db.OrgPermission) func(*fasthttp.RequestCtx) bool {
	return func(ctx *fasthttp.RequestCtx) bool {
		member, ok := checkOrgMember(ctx)
		if !ok {
			return false
		}

		q := db.New(dblib.DbCtx)
		role, err := q.GetOrganizationRoleByID(context.Background(), member.Role)
		if err != nil {
			httplib.ErrForbidden("Insufficient permissions").Send(ctx)
			return false
		}

		for _, rolePerm := range role.OrgPermissions {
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

// RequireOrgPermission returns a middleware that checks the caller has a specific org permission.
func RequireOrgPermission(perm db.OrgPermission) func(*fasthttp.RequestCtx) bool {
	return func(ctx *fasthttp.RequestCtx) bool {
		member, ok := checkOrgMember(ctx)
		if !ok {
			return false
		}

		q := db.New(dblib.DbCtx)
		role, err := q.GetOrganizationRoleByID(context.Background(), member.Role)
		if err != nil {
			httplib.ErrForbidden("Insufficient permissions").Send(ctx)
			return false
		}

		for _, p := range role.OrgPermissions {
			if p == perm {
				return true
			}
		}

		httplib.ErrForbidden("Insufficient permissions").Send(ctx)
		return false
	}
}

// RequireOrgMembersPermission returns a middleware that checks the caller has a specific members permission.
func RequireOrgMembersPermission(perm db.OrgMembersPermission) func(*fasthttp.RequestCtx) bool {
	return func(ctx *fasthttp.RequestCtx) bool {
		member, ok := checkOrgMember(ctx)
		if !ok {
			return false
		}

		q := db.New(dblib.DbCtx)
		role, err := q.GetOrganizationRoleByID(context.Background(), member.Role)
		if err != nil {
			httplib.ErrForbidden("Insufficient permissions").Send(ctx)
			return false
		}

		for _, p := range role.MembersPermissions {
			if p == perm {
				return true
			}
		}

		httplib.ErrForbidden("Insufficient permissions").Send(ctx)
		return false
	}
}

// RequireOrgRolesPermission returns a middleware that checks the caller has a specific roles permission.
func RequireOrgRolesPermission(perm db.OrgRolesPermission) func(*fasthttp.RequestCtx) bool {
	return func(ctx *fasthttp.RequestCtx) bool {
		member, ok := checkOrgMember(ctx)
		if !ok {
			return false
		}

		q := db.New(dblib.DbCtx)
		role, err := q.GetOrganizationRoleByID(context.Background(), member.Role)
		if err != nil {
			httplib.ErrForbidden("Insufficient permissions").Send(ctx)
			return false
		}

		for _, p := range role.RolesPermissions {
			if p == perm {
				return true
			}
		}

		httplib.ErrForbidden("Insufficient permissions").Send(ctx)
		return false
	}
}

// checkOrgMember resolves org + user from context and returns the member record.
func checkOrgMember(ctx *fasthttp.RequestCtx) (db.OrganizationMember, bool) {
	authUser, ok := ctx.UserValue("auth_user").(*authlib.AuthUser)
	if !ok || authUser == nil {
		httplib.ErrUnauthorized("Unauthorized").Send(ctx)
		return db.OrganizationMember{}, false
	}

	orgIDStr := fmt.Sprintf("%v", ctx.UserValue("orgId"))
	var orgID pgtype.UUID
	if err := orgID.Scan(orgIDStr); err != nil {
		httplib.ErrNotFound("Organization not found").Send(ctx)
		return db.OrganizationMember{}, false
	}

	var userID pgtype.UUID
	if err := userID.Scan(authUser.ID); err != nil {
		httplib.ErrUnauthorized("Unauthorized").Send(ctx)
		return db.OrganizationMember{}, false
	}

	q := db.New(dblib.DbCtx)

	// Verify the org exists and is not soft-deleted.
	if _, err := q.GetOrganizationByID(context.Background(), orgID); err != nil {
		httplib.ErrNotFound("Organization not found").Send(ctx)
		return db.OrganizationMember{}, false
	}

	member, err := q.GetOrganizationMember(context.Background(), db.GetOrganizationMemberParams{
		Organization: orgID,
		User:         userID,
	})
	if err != nil {
		httplib.ErrForbidden("Insufficient permissions").Send(ctx)
		return db.OrganizationMember{}, false
	}

	return member, true
}
