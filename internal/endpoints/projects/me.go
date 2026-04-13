package projects

import (
	"context"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5"
)

type GetProjectMeEndpoint struct{}

func (GetProjectMeEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/projects/{projectId}/me" }
func (GetProjectMeEndpoint) GetMethod() string  { return "GET" }
func (GetProjectMeEndpoint) GetSummary() string { return "Get current user's role and permissions in a project" }

func (GetProjectMeEndpoint) Handle(
	req httplib.Request[schemas.ProjectPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectMemberMeResponse] {
	_, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberMeResponse]{
			StatusCode: http.StatusBadRequest,
			Message:    httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"},
		}
	}

	projectID, err := conv.ParseUUID(req.PathParams.ProjectID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberMeResponse]{
			StatusCode: http.StatusBadRequest,
			Message:    httplib.ResponseMessage{Code: "bad-request", Text: "Invalid project ID"},
		}
	}

	authUser, ok := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)
	if !ok || authUser == nil {
		return httplib.Response[schemas.ProjectMemberMeResponse]{
			StatusCode: http.StatusUnauthorized,
			Message:    httplib.ResponseMessage{Code: "unauthorized", Text: "Unauthorized"},
		}
	}

	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[schemas.ProjectMemberMeResponse]{
			StatusCode: http.StatusUnauthorized,
			Message:    httplib.ResponseMessage{Code: "unauthorized", Text: "Unauthorized"},
		}
	}

	q := req.Db()

	if _, err := q.GetProjectByID(context.Background(), projectID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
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
		User:    userID,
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
