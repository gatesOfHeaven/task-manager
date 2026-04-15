package organizations

import (
	"database/sql"
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListOrgsEndpoint struct{}

func (ListOrgsEndpoint) GetPath() string    { return "/api/v1/organizations" }
func (ListOrgsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListOrgsEndpoint) GetSummary() string { return "List organizations for the current user" }

func (e ListOrgsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.OrgResponse] {
	userID, err := dblib.ParseUUID(httplib.Resolve[dtos.UserDTO](req.Ctx).ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.OrgResponse](err)
	}

	orgs, err := dblib.Queries().ListOrganizationsByMemberWithRole(req.Ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.successResponse([]db.ListOrganizationsByMemberWithRoleRow{})
		}
		return httplib.ErrInternal[[]schemas.OrgResponse](err)
	}
	return e.successResponse(orgs)
}

func (ListOrgsEndpoint) successResponse(orgs []db.ListOrganizationsByMemberWithRoleRow) httplib.Response[[]schemas.OrgResponse] {
	result := make([]schemas.OrgResponse, 0, len(orgs))
	for _, o := range orgs {
		result = append(result, schemas.OrgResponse{
			ID:          o.ID,
			Name:        o.Name,
			Description: o.Description,
			Owner:       o.Owner,
			RoleName:    o.RoleName,
			CreatedAt:   o.CreatedAt,
		})
	}

	return httplib.Response[[]schemas.OrgResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Organizations retrieved"},
		Data:       result,
	}
}
