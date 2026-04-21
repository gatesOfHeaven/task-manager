package analytics

import (
	"net/http"
	"time"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type projectTasksQueryParams struct {
	StartDate string `query:"startDate" validate:"required"`
	EndDate   string `query:"endDate"   validate:"required"`
	Interval  string `query:"interval"`
}

var validIntervals = map[string]string{
	"day":   "1 day",
	"week":  "1 week",
	"month": "1 month",
}

type ProjectTaskTimeSeriesEndpoint struct{}

func (ProjectTaskTimeSeriesEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/analytics/tasks"
}
func (ProjectTaskTimeSeriesEndpoint) GetMethod() string  { return http.MethodGet }
func (ProjectTaskTimeSeriesEndpoint) GetSummary() string { return "Get project task time-series" }

func (ProjectTaskTimeSeriesEndpoint) Handle(
	req httplib.Request[pkg.None, projectTasksQueryParams, pkg.None, pkg.None],
) httplib.Response[schemas.ProjectTaskTimeSeriesResponse] {
	project := httplib.Resolve[db.Project](req.Ctx)
	q := req.QueryParams

	if q.StartDate == "" || q.EndDate == "" {
		return httplib.ErrBadRequest[schemas.ProjectTaskTimeSeriesResponse]("MISSING_DATE_RANGE")
	}

	sd, err := dblib.ParseTimestamp(q.StartDate)
	if err != nil {
		return httplib.ErrBadRequest[schemas.ProjectTaskTimeSeriesResponse]("INVALID_DATE_RANGE")
	}
	ed, err := dblib.ParseTimestamp(q.EndDate)
	if err != nil {
		return httplib.ErrBadRequest[schemas.ProjectTaskTimeSeriesResponse]("INVALID_DATE_RANGE")
	}
	if sd.Time.After(ed.Time) {
		return httplib.ErrBadRequest[schemas.ProjectTaskTimeSeriesResponse]("INVALID_DATE_RANGE")
	}
	if ed.Time.Sub(sd.Time) > 2*365*24*time.Hour {
		return httplib.ErrBadRequest[schemas.ProjectTaskTimeSeriesResponse]("DATE_RANGE_TOO_LARGE")
	}

	intervalStr := "week"
	if q.Interval != "" {
		if _, ok := validIntervals[q.Interval]; !ok {
			return httplib.ErrBadRequest[schemas.ProjectTaskTimeSeriesResponse]("INVALID_INTERVAL")
		}
		intervalStr = q.Interval
	}

	interval := pgtype.Interval{}
	if err := interval.Scan(validIntervals[intervalStr]); err != nil {
		return httplib.ErrInternal[schemas.ProjectTaskTimeSeriesResponse](err)
	}

	rows, err := dblib.Queries().GetProjectTaskTimeSeries(req.Ctx, db.GetProjectTaskTimeSeriesParams{
		Column1: sd,
		Column2: ed,
		Column3: interval,
		Project: project.ID,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.ProjectTaskTimeSeriesResponse](err)
	}

	series := make([]schemas.TimeSeriesPeriod, len(rows))
	var totalCreated, totalCompleted, peakCompleted int64
	var peakPeriod *string
	for i, r := range rows {
		series[i] = schemas.TimeSeriesPeriod{
			PeriodStart: r.PeriodStart,
			PeriodEnd:   r.PeriodEnd,
			Created:     r.Created,
			Completed:   r.Completed,
		}
		totalCreated += r.Created
		totalCompleted += r.Completed
		if r.Completed > peakCompleted {
			peakCompleted = r.Completed
			s := r.PeriodStart
			peakPeriod = &s
		}
	}

	var avgVelocity float64
	if len(rows) > 0 {
		avgVelocity = float64(totalCompleted) / float64(len(rows))
	}
	if peakCompleted == 0 {
		peakPeriod = nil
	}

	return httplib.Response[schemas.ProjectTaskTimeSeriesResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "SUCCESS", Text: "Task time-series fetched successfully"},
		Data: schemas.ProjectTaskTimeSeriesResponse{
			Interval: intervalStr,
			Series:   series,
			Summary: schemas.TimeSeriesSummary{
				TotalCreated:       totalCreated,
				TotalCompleted:     totalCompleted,
				AverageVelocity:    avgVelocity,
				PeakVelocityPeriod: peakPeriod,
			},
		},
	}
}
