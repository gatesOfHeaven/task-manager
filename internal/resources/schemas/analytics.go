package schemas

import "github.com/jackc/pgx/v5/pgtype"

// ── Org-level analytics ───────────────────────────────────────────────────────

type OrgOverviewResponse struct {
	ProjectsCount      int64 `json:"projectsCount"`
	ActiveSprintsCount int64 `json:"activeSprintsCount"`
	MembersCount       int64 `json:"membersCount"`
	TasksCount         int64 `json:"tasksCount"`
}

type OrgProjectsSummaryResponse struct {
	Total    int64                  `json:"total"`
	Projects []OrgProjectSummaryItem `json:"projects"`
}

type OrgProjectSummaryItem struct {
	ID                 pgtype.UUID        `json:"id"`
	Code               string             `json:"code"`
	Name               string             `json:"name"`
	TasksCount         int64              `json:"tasksCount"`
	ActiveSprintsCount int64              `json:"activeSprintsCount"`
	MembersCount       int64              `json:"membersCount"`
	LastActivityAt     pgtype.Timestamptz `json:"lastActivityAt"`
}

type OrgMembersActivityResponse struct {
	Members []OrgMemberActivityItem `json:"members"`
}

type OrgMemberActivityItem struct {
	UserID             pgtype.UUID `json:"userId"`
	Name               string      `json:"name"`
	Email              string      `json:"email"`
	RoleName           string      `json:"roleName"`
	AssignedTasksCount int64       `json:"assignedTasksCount"`
}

// ── Project-level analytics ───────────────────────────────────────────────────

type ProjectOverviewResponse struct {
	SprintsCount          int64              `json:"sprintsCount"`
	ActiveSprintsCount    int64              `json:"activeSprintsCount"`
	CompletedSprintsCount int64              `json:"completedSprintsCount"`
	MembersCount          int64              `json:"membersCount"`
	TasksCount            int64              `json:"tasksCount"`
	TasksByStatus         []TaskByStatusItem `json:"tasksByStatus"`
	RecentActivity        []RecentActivityItem `json:"recentActivity"`
}

type TaskByStatusItem struct {
	StatusID   pgtype.UUID `json:"statusId"`
	StatusName string      `json:"statusName"`
	Count      int64       `json:"count"`
}

type RecentActivityItem struct {
	UserID     pgtype.UUID        `json:"userId"`
	UserName   string             `json:"userName"`
	Action     string             `json:"action"`
	EntityID   pgtype.UUID        `json:"entityId"`
	EntityType string             `json:"entityType"`
	OccurredAt pgtype.Timestamptz `json:"occurredAt"`
}

type ProjectSprintsResponse struct {
	Total   int64               `json:"total"`
	Sprints []ProjectSprintItem `json:"sprints"`
}

type ProjectSprintItem struct {
	ID         pgtype.UUID        `json:"id"`
	Name       string             `json:"name"`
	StartDate  pgtype.Timestamptz `json:"startDate"`
	EndDate    pgtype.Timestamptz `json:"endDate"`
	TasksCount int64              `json:"tasksCount"`
}

type ProjectTaskTimeSeriesResponse struct {
	Interval string             `json:"interval"`
	Series   []TimeSeriesPeriod `json:"series"`
	Summary  TimeSeriesSummary  `json:"summary"`
}

type TimeSeriesPeriod struct {
	PeriodStart string `json:"periodStart"`
	PeriodEnd   string `json:"periodEnd"`
	Created     int64  `json:"created"`
	Completed   int64  `json:"completed"`
}

type TimeSeriesSummary struct {
	TotalCreated       int64  `json:"totalCreated"`
	TotalCompleted     int64  `json:"totalCompleted"`
	AverageVelocity    float64 `json:"averageVelocity"`
	PeakVelocityPeriod *string `json:"peakVelocityPeriod"`
}

type ProjectTeamResponse struct {
	Members []ProjectTeamMemberItem `json:"members"`
}

type ProjectTeamMemberItem struct {
	UserID             pgtype.UUID `json:"userId"`
	Name               string      `json:"name"`
	Email              string      `json:"email"`
	Role               string      `json:"role"`
	AssignedTasksCount int64       `json:"assignedTasksCount"`
}
