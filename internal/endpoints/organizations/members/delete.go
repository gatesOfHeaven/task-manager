package members

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteMemberEndpoint struct{}

func (DeleteMemberEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/members/{memberId}"
}
func (DeleteMemberEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeleteMemberEndpoint) GetSummary() string { return "Remove a member from an organization" }

func (DeleteMemberEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	memberID := httplib.Resolve[db.GetOrganizationMemberInfoByIDRow](req.Ctx).OrganizationMember.ID
	if _, err := dblib.Queries().DeleteOrganizationMember(req.Ctx, memberID); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
