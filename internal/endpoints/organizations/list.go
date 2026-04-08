package organizations

import (
	"context"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"task-manager/internal/db"
)

type ListOrgsEndpoint struct{}

func (ListOrgsEndpoint) GetPath() string    { return "/api/v1/organizations" }
func (ListOrgsEndpoint) GetMethod() string  { return "GET" }
func (ListOrgsEndpoint) GetSummary() string { return "List organizations for the current user" }

func (ListOrgsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.OrgResponse] {
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	userID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[[]schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	q := db.New(dblib.DbCtx)
	orgs, err := q.ListOrganizationsByMemberWithRole(context.Background(), userID)
	if err != nil {
		return httplib.Response[[]schemas.OrgResponse]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	result := make([]schemas.OrgResponse, len(orgs))
	for i, org := range orgs {
		result[i] = schemas.OrgResponse{
			ID:          org.ID,
			Name:        org.Name,
			Description: org.Description,
			Owner:       org.Owner,
			RoleName:    org.RoleName,
			CreatedAt:   org.CreatedAt,
		}
	}

	return httplib.Response[[]schemas.OrgResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Organizations retrieved"},
		Data:       result,
	}
}
