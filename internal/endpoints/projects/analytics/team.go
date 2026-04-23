package analytics

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type projectTeamQueryParams struct {
	StartDate string `query:"startDate"`
	EndDate   string `query:"endDate"`
}

type ProjectTeamActivityEndpoint struct{}

func (ProjectTeamActivityEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/analytics/team"
}
func (ProjectTeamActivityEndpoint) GetMethod() string  { return http.MethodGet }
func (ProjectTeamActivityEndpoint) GetSummary() string { return "Get project team activity analytics" }

func (ProjectTeamActivityEndpoint) Handle(
	req httplib.Request[pkg.None, projectTeamQueryParams, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectTeamResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	q := req.QueryParams

	if q.StartDate != "" && q.EndDate != "" {
		sd, err1 := dblib.ParseTimestamp(q.StartDate)
		ed, err2 := dblib.ParseTimestamp(q.EndDate)
		if err1 != nil || err2 != nil {
			return httplib.ErrBadRequest[schemas.ProjectTeamResponse]("INVALID_DATE_RANGE")
		}
		if sd.Time.After(ed.Time) {
			return httplib.ErrBadRequest[schemas.ProjectTeamResponse]("INVALID_DATE_RANGE")
		}
	}

	sd, _ := dblib.ParseTimestamp(q.StartDate)
	ed, _ := dblib.ParseTimestamp(q.EndDate)

	rows, err := dblib.Queries().GetProjectTeamActivity(req.Ctx, db.GetProjectTeamActivityParams{
		Project: project.ID,
		Column2: sd,
		Column3: ed,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectTeamResponse](err)
	}

	members := make([]schemas.ProjectTeamMemberItem, len(rows))
	for i, r := range rows {
		members[i] = schemas.ProjectTeamMemberItem{
			UserID:             r.UserID,
			Name:               r.Name,
			Email:              r.Email,
			Role:               r.Role,
			AssignedTasksCount: r.AssignedTasksCount,
		}
	}

	return httplib.Response[schemas.ProjectTeamResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "SUCCESS", Text: "Team activity fetched successfully"},
		Data:       schemas.ProjectTeamResponse{Members: members},
	}
}
