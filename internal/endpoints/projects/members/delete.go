package members

import (
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteProjectMemberEndpoint struct{}

func (DeleteProjectMemberEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/members/{memberId}"
}
func (DeleteProjectMemberEndpoint) GetMethod() string  { return http.MethodDelete }
func (DeleteProjectMemberEndpoint) GetSummary() string { return "Remove a member from a project" }

func (DeleteProjectMemberEndpoint) Handle(
	req httplib.Request[schemas.ProjectMemberPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	memberID, err := dblib.ParseUUID(req.PathParams.MemberID)
	if err != nil {
		return httplib.ErrUnprocessable[pkg.None]("Invalid member ID")
	}

	if _, err = dblib.Queries().DeleteProjectMember(req.Ctx, memberID); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}
	return httplib.Response[pkg.None]{
		StatusCode: http.StatusNoContent,
		Message: httplib.ResponseMessage{Code: "success", Text: "Member removed"},
	}
}
