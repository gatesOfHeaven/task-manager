package analytics

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type orgMembersQueryParams struct {
	StartDate string `query:"startDate"`
	EndDate   string `query:"endDate"`
}

type OrgMembersActivityEndpoint struct{}

func (OrgMembersActivityEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/analytics/members"
}
func (OrgMembersActivityEndpoint) GetMethod() string  { return http.MethodGet }
func (OrgMembersActivityEndpoint) GetSummary() string { return "Get organization member activity analytics" }

func (OrgMembersActivityEndpoint) Handle(
	req httplib.Request[pkg.None, orgMembersQueryParams, pkg.None, pkg.None],
) httplib.Response[schemas.OrgMembersActivityResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)
	q := req.QueryParams

	if q.StartDate != "" && q.EndDate != "" {
		sd, err1 := dblib.ParseTimestamp(q.StartDate)
		ed, err2 := dblib.ParseTimestamp(q.EndDate)
		if err1 != nil || err2 != nil {
			return httplib.ErrBadRequest[schemas.OrgMembersActivityResponse]("INVALID_DATE_RANGE")
		}
		if sd.Time.After(ed.Time) {
			return httplib.ErrBadRequest[schemas.OrgMembersActivityResponse]("INVALID_DATE_RANGE")
		}
	}

	sd, _ := dblib.ParseTimestamp(q.StartDate)
	ed, _ := dblib.ParseTimestamp(q.EndDate)

	rows, err := dblib.Queries().GetOrgMembersActivity(req.Ctx, db.GetOrgMembersActivityParams{
		Organization: org.ID,
		Column2:      sd,
		Column3:      ed,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.OrgMembersActivityResponse](err)
	}

	members := make([]schemas.OrgMemberActivityItem, len(rows))
	for i, r := range rows {
		members[i] = schemas.OrgMemberActivityItem{
			UserID:             r.UserID,
			Name:               r.Name,
			Email:              r.Email,
			RoleName:           r.RoleName,
			AssignedTasksCount: r.AssignedTasksCount,
		}
	}

	return httplib.Response[schemas.OrgMembersActivityResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "SUCCESS", Text: "Member activity fetched successfully"},
		Data:       schemas.OrgMembersActivityResponse{Members: members},
	}
}
