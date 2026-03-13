package members

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"
)

type DeleteMemberEndpoint struct{}

func (DeleteMemberEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/members/{memberId}" }
func (DeleteMemberEndpoint) GetMethod() string  { return "DELETE" }
func (DeleteMemberEndpoint) GetSummary() string { return "Remove a member from an organization" }

func (DeleteMemberEndpoint) Handle(
	req httplib.Request[schemas.OrgMemberPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	memberID, err := conv.ParseUUID(req.PathParams.MemberID)
	if err != nil {
		return httplib.ErrNotFound("Member not found")
	}

	if _, err := req.Db().DeleteOrganizationMember(context.Background(), memberID); err != nil {
		return httplib.ErrInternal()
	}

	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
