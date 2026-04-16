package projects

import (
	"context"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type GetProjectMeEndpoint struct{}

func (GetProjectMeEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/me"
}
func (GetProjectMeEndpoint) GetMethod() string { return "GET" }
func (GetProjectMeEndpoint) GetSummary() string {
	return "Get current user's role and permissions in a project"
}

func (GetProjectMeEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectMemberMeResponse] {
	_, err := dblib.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberMeResponse]{
			StatusCode: http.StatusBadRequest,
			Message:    httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"},
		}
	}

	projectID, err := dblib.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberMeResponse]{
			StatusCode: http.StatusBadRequest,
			Message:    httplib.ResponseMessage{Code: "bad-request", Text: "Invalid project ID"},
		}
	}

	q := dblib.Queries()

	if _, err := q.GetProjectByID(context.Background(), projectID); err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.Response[schemas.ProjectMemberMeResponse]{
				StatusCode: http.StatusNotFound,
				Message:    httplib.ResponseMessage{Code: "not-found", Text: "Project not found"},
			}
		}
		return httplib.Response[schemas.ProjectMemberMeResponse]{
			StatusCode: http.StatusInternalServerError,
			Message:    httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"},
		}
	}

	member, err := q.GetProjectMember(context.Background(), db.GetProjectMemberParams{
		Project: projectID,
		User:    httplib.Resolve[dtos.UserDTO](req.Ctx).GetUUID(),
	})
	if err != nil {
		return httplib.Response[schemas.ProjectMemberMeResponse]{
			StatusCode: http.StatusForbidden,
			Message:    httplib.ResponseMessage{Code: "forbidden", Text: "Not a project member"},
		}
	}

	role, err := q.GetProjectRoleByID(context.Background(), member.Role)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberMeResponse]{
			StatusCode: http.StatusForbidden,
			Message:    httplib.ResponseMessage{Code: "forbidden", Text: "Role not found"},
		}
	}

	return httplib.Response[schemas.ProjectMemberMeResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data: schemas.ProjectMemberMeResponse{
			Role:            role.Name,
			Permissions:     role.Permissions,
			TaskPermissions: role.TaskPermissions,
		},
	}
}
