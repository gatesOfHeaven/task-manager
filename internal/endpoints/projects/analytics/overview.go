package analytics

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ProjectOverviewEndpoint struct{}

func (ProjectOverviewEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/analytics/overview"
}
func (ProjectOverviewEndpoint) GetMethod() string  { return http.MethodGet }
func (ProjectOverviewEndpoint) GetSummary() string { return "Get project analytics overview" }

func (ProjectOverviewEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectOverviewResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	q := dblib.Queries()

	overview, err := q.GetProjectAnalyticsOverview(req.Ctx, project.ID)
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectOverviewResponse](err)
	}

	statusRows, err := q.GetProjectTasksByStatus(req.Ctx, project.ID)
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectOverviewResponse](err)
	}

	activityRows, err := q.GetProjectRecentActivity(req.Ctx, project.ID)
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectOverviewResponse](err)
	}

	tasksByStatus := make([]schemas.TaskByStatusItem, len(statusRows))
	for i, r := range statusRows {
		tasksByStatus[i] = schemas.TaskByStatusItem{
			StatusID:   r.StatusID,
			StatusName: r.StatusName,
			Count:      r.Count,
		}
	}

	recentActivity := make([]schemas.RecentActivityItem, len(activityRows))
	for i, r := range activityRows {
		recentActivity[i] = schemas.RecentActivityItem{
			UserID:     r.UserID,
			UserName:   r.UserName,
			Action:     r.Action,
			EntityID:   r.EntityID,
			EntityType: r.EntityType,
			OccurredAt: r.OccurredAt,
		}
	}

	return httplib.Response[schemas.ProjectOverviewResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "SUCCESS", Text: "Project overview fetched successfully"},
		Data: schemas.ProjectOverviewResponse{
			SprintsCount:          overview.SprintsCount,
			ActiveSprintsCount:    overview.ActiveSprintsCount,
			CompletedSprintsCount: overview.CompletedSprintsCount,
			MembersCount:          overview.MembersCount,
			TasksCount:            overview.TasksCount,
			TasksByStatus:         tasksByStatus,
			RecentActivity:        recentActivity,
		},
	}
}
