package analytics

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type orgOverviewQueryParams struct {
	StartDate string `query:"startDate"`
	EndDate   string `query:"endDate"`
}

type OrgOverviewEndpoint struct{}

func (OrgOverviewEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/analytics/overview"
}
func (OrgOverviewEndpoint) GetMethod() string  { return http.MethodGet }
func (OrgOverviewEndpoint) GetSummary() string { return "Get organization analytics overview" }

func (OrgOverviewEndpoint) Handle(
	req httplib.Request[pkg.None, orgOverviewQueryParams, pkg.None, pkg.None],
) httplib.Response[schemas.OrgOverviewResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)

	var startDate, endDate = req.QueryParams.StartDate, req.QueryParams.EndDate
	if startDate != "" && endDate != "" {
		sd, err1 := dblib.ParseTimestamp(startDate)
		ed, err2 := dblib.ParseTimestamp(endDate)
		if err1 != nil || err2 != nil {
			return httplib.ErrBadRequest[schemas.OrgOverviewResponse]("INVALID_DATE_RANGE")
		}
		if sd.Time.After(ed.Time) {
			return httplib.ErrBadRequest[schemas.OrgOverviewResponse]("INVALID_DATE_RANGE")
		}
	}

	sd, _ := dblib.ParseTimestamp(startDate)
	ed, _ := dblib.ParseTimestamp(endDate)

	row, err := dblib.Queries().GetOrgAnalyticsOverview(req.Ctx, db.GetOrgAnalyticsOverviewParams{
		Organization: org.ID,
		Column2:      sd,
		Column3:      ed,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.OrgOverviewResponse](err)
	}

	return httplib.Response[schemas.OrgOverviewResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "SUCCESS", Text: "Organization overview fetched successfully"},
		Data: schemas.OrgOverviewResponse{
			ProjectsCount:      row.ProjectsCount,
			ActiveSprintsCount: row.ActiveSprintsCount,
			MembersCount:       row.MembersCount,
			TasksCount:         row.TasksCount,
		},
	}
}
