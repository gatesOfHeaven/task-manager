package middlewares

import (
	"fmt"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/valyala/fasthttp"
)

func OrganizationMemberInvitationPermissionMiddleware(permission db.OrgMembersPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("organization-member-%s", permission),
		PreRequisites: []httplib.Middleware{OrganizationPermissionMiddleware(db.OrgPermissionOrgRead)},

		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			for _, p := range httplib.Resolve[db.OrganizationRole](ctx).MembersPermissions {
				if p == permission {
					next(ctx)
					return
				}
			}
			httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
		},
	}
}

// check permission to operate on a specific member
func OrganizationMemberPermissionMiddleware(permission db.OrgMembersPermission) httplib.Middleware {
	return httplib.Middleware{
		ID:            fmt.Sprintf("organization-member-%s-subject", permission),
		PreRequisites: []httplib.Middleware{OrganizationMemberInvitationPermissionMiddleware(permission)},

		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			req, valid := httplib.NewRequest[OrganizationMemberSubjectPathParams, pkg.None, pkg.None, pkg.None](ctx)
			if !valid {
				httplib.ErrUnprocessable[pkg.None]("Invalid member ID").Send(ctx)
				return
			}
			memberID, err := dblib.ParseUUID(req.PathParams.MemberID)
			if err != nil {
				httplib.ErrBadRequest[pkg.None]("Invalid member ID").Send(ctx)
				return
			}

			memberInfo, err := dblib.Queries().GetOrganizationMemberInfoByID(req.Ctx, memberID)
			if err != nil {
				if dblib.NoRowsErr(err) {
					httplib.ErrNotFound[pkg.None]("Member not found").Send(ctx)
					return
				}
				httplib.ErrInternal[pkg.None](err).Send(ctx)
				return
			}

			for _, p := range memberInfo.OrganizationRole.MembersPermissions {
				if p == permission {
					httplib.ErrForbidden[pkg.None]("Insufficient permissions").Send(ctx)
					return
				}
			}
			httplib.Provide(ctx, memberInfo)
			next(ctx)
		},
	}
}

type OrganizationMemberSubjectPathParams struct {
	OrganizationPathParams
	MemberID string `path:"memberId" validate:"required,uuid"`
}
