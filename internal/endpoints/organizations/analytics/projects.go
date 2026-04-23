// internal/endpoints/organizations/analytics/projects.go
package analytics

import (
	"net/http"
	"strconv"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/constants"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type orgProjectsQueryParams struct {
	StartDate string `query:"startDate"`
	EndDate   string `query:"endDate"`
	Limit     string `query:"limit"`
	Offset    string `query:"offset"`
}

type OrgProjectsSummaryEndpoint struct{}

func (OrgProjectsSummaryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/analytics/projects"
}
func (OrgProjectsSummaryEndpoint) GetMethod() string  { return http.MethodGet }
func (OrgProjectsSummaryEndpoint) GetSummary() string { return "Get organization projects analytics summary" }

func (OrgProjectsSummaryEndpoint) Handle(
	req httplib.Request[pkg.None, orgProjectsQueryParams, pkg.None, pkg.None],
) httplib.Response[schemas.OrgProjectsSummaryResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)
	q := req.QueryParams

	// Validate pagination
	limit := int32(20)
	offset := int32(0)
	if q.Limit != "" {
		l, err := strconv.ParseInt(q.Limit, 10, 32)
		if err != nil || l <= 0 || l > 100 {
			return httplib.ErrBadRequest[schemas.OrgProjectsSummaryResponse](constants.ErrorCodeInvalidPagination)
		}
		limit = int32(l)
	}
	if q.Offset != "" {
		o, err := strconv.ParseInt(q.Offset, 10, 32)
		if err != nil || o < 0 {
			return httplib.ErrBadRequest[schemas.OrgProjectsSummaryResponse](constants.ErrorCodeInvalidPagination)
		}
		offset = int32(o)
	}

	// Validate date range
	if q.StartDate != "" && q.EndDate != "" {
		sd, err1 := dblib.ParseTimestamp(q.StartDate)
		ed, err2 := dblib.ParseTimestamp(q.EndDate)
		if err1 != nil || err2 != nil {
			return httplib.ErrBadRequest[schemas.OrgProjectsSummaryResponse](constants.ErrorCodeInvalidDateRange)
		}
		if sd.Time.After(ed.Time) {
			return httplib.ErrBadRequest[schemas.OrgProjectsSummaryResponse](constants.ErrorCodeInvalidDateRange)
		}
	}

	rows, err := dblib.Queries().GetOrgProjectsSummary(req.Ctx, db.GetOrgProjectsSummaryParams{
		Organization: org.ID,
		Limit:        limit,
		Offset:       offset,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.OrgProjectsSummaryResponse](err)
	}

	var total int64
	items := make([]schemas.OrgProjectSummaryItem, 0, len(rows))
	for _, r := range rows {
		if total == 0 {
			total = r.TotalCount
		}
		lastActivity := pgtype.Timestamptz{}
		if r.LastActivityAt != nil {
			if ts, ok := r.LastActivityAt.(pgtype.Timestamptz); ok {
				lastActivity = ts
			}
		}
		items = append(items, schemas.OrgProjectSummaryItem{
			ID:                 r.ID,
			Code:               r.Code,
			Name:               r.Name,
			TasksCount:         r.TasksCount,
			ActiveSprintsCount: r.ActiveSprintsCount,
			MembersCount:       r.MembersCount,
			LastActivityAt:     lastActivity,
		})
	}

	return httplib.Response[schemas.OrgProjectsSummaryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "SUCCESS", Text: "Projects summary fetched successfully"},
		Data: schemas.OrgProjectsSummaryResponse{
			Total:    total,
			Projects: items,
		},
	}
}