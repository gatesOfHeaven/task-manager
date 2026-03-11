package members

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/conv"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeleteProjectMemberEndpoint struct{}

func (DeleteProjectMemberEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/members/{memberId}"
}
func (DeleteProjectMemberEndpoint) GetMethod() string  { return "DELETE" }
func (DeleteProjectMemberEndpoint) GetSummary() string { return "Remove a member from a project" }

func (DeleteProjectMemberEndpoint) Handle(
	req httplib.Request[schemas.ProjectMemberPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	memberID, err := conv.ParseUUID(req.PathParams.MemberID)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid member ID"}}
	}

	if _, err = db.New(dblib.DbCtx).DeleteProjectMember(context.Background(), memberID); err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Member not found"}}
	}

	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent, Message: httplib.ResponseMessage{Code: "success", Text: "Member removed"}}
}
