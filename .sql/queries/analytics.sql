-- name: GetOrgAnalyticsOverview :one
SELECT
    (SELECT count(*) FROM projects p0
     WHERE p0.organization = $1 AND p0.deleted_at IS NULL) AS projects_count,

    (SELECT count(*) FROM sprints s0
     JOIN projects p0 ON p0.id = s0.project
     WHERE p0.organization = $1
       AND s0.deleted_at IS NULL
       AND s0.end_date >= now()
       AND s0.start_date <= now()
       AND ($2::timestamptz IS NULL OR s0.start_date >= $2)
       AND ($3::timestamptz IS NULL OR s0.end_date   <= $3)) AS active_sprints_count,

    (SELECT count(*) FROM organization_members om0
     WHERE om0.organization = $1
       AND om0.deleted_at IS NULL
       AND om0.status = 'active') AS members_count,

    (SELECT count(*) FROM tasks t0
     JOIN sprints s0 ON s0.id = t0.sprint
     JOIN projects p0 ON p0.id = s0.project
     WHERE p0.organization = $1
       AND t0.deleted_at IS NULL
       AND ($2::timestamptz IS NULL OR t0.created_at >= $2)
       AND ($3::timestamptz IS NULL OR t0.created_at <= $3)) AS tasks_count;

-- name: GetOrgProjectsSummary :many
SELECT
    p.id,
    p.code,
    p.name,
    (SELECT count(*) FROM tasks t0
     JOIN sprints s0 ON s0.id = t0.sprint
     WHERE s0.project = p.id AND t0.deleted_at IS NULL) AS tasks_count,
    (SELECT count(*) FROM sprints s0
     WHERE s0.project = p.id
       AND s0.deleted_at IS NULL
       AND s0.end_date >= now()
       AND s0.start_date <= now()) AS active_sprints_count,
    (SELECT count(*) FROM project_members pm0
     WHERE pm0.project = p.id AND pm0.deleted_at IS NULL AND pm0.status = 'active') AS members_count,
    GREATEST(
        (SELECT max(t0.updated_at) FROM tasks t0
         JOIN sprints s0 ON s0.id = t0.sprint
         WHERE s0.project = p.id AND t0.deleted_at IS NULL),
        (SELECT max(s0.updated_at) FROM sprints s0
         WHERE s0.project = p.id AND s0.deleted_at IS NULL)
    ) AS last_activity_at,
    count(*) OVER() AS total_count
FROM projects p
WHERE p.organization = $1
  AND p.deleted_at IS NULL
ORDER BY p.created_at DESC
LIMIT  $2
OFFSET $3;

-- name: GetOrgMembersActivity :many
SELECT
    u.id   AS user_id,
    u.name,
    u.email,
    r.name AS role_name,
    (SELECT count(*)
     FROM task_assignees ta0
     JOIN tasks t0 ON t0.id = ta0.task_id
     JOIN sprints s0 ON s0.id = t0.sprint
     JOIN projects p0 ON p0.id = s0.project
     WHERE ta0.user_id = u.id
       AND p0.organization = $1
       AND t0.deleted_at IS NULL
       AND ($2::timestamptz IS NULL OR ta0.created_at >= $2)
       AND ($3::timestamptz IS NULL OR ta0.created_at <= $3)) AS assigned_tasks_count
FROM organization_members om
JOIN users u ON u.id = om."user"
JOIN organization_roles r ON r.id = om.role
WHERE om.organization = $1
  AND om.deleted_at IS NULL
  AND om.status = 'active'
ORDER BY u.name;

-- name: GetProjectAnalyticsOverview :one
SELECT
    (SELECT count(*) FROM sprints s0
     WHERE s0.project = $1 AND s0.deleted_at IS NULL) AS sprints_count,
    (SELECT count(*) FROM sprints s0
     WHERE s0.project = $1 AND s0.deleted_at IS NULL
       AND s0.end_date >= now() AND s0.start_date <= now()) AS active_sprints_count,
    (SELECT count(*) FROM sprints s0
     WHERE s0.project = $1 AND s0.deleted_at IS NULL
       AND s0.end_date < now()) AS completed_sprints_count,
    (SELECT count(*) FROM project_members pm0
     WHERE pm0.project = $1 AND pm0.deleted_at IS NULL AND pm0.status = 'active') AS members_count,
    (SELECT count(*) FROM tasks t0
     JOIN sprints s0 ON s0.id = t0.sprint
     WHERE s0.project = $1 AND t0.deleted_at IS NULL) AS tasks_count;

-- name: GetProjectTasksByStatus :many
SELECT
    st.id   AS status_id,
    st.name AS status_name,
    count(t.id) AS count
FROM tasks t
JOIN sprints s ON s.id = t.sprint
JOIN statuses st ON st.id = t.status
WHERE s.project   = $1
  AND t.deleted_at IS NULL
GROUP BY st.id, st.name
ORDER BY count DESC;

-- name: GetProjectRecentActivity :many
SELECT
    u.id    AS user_id,
    u.name  AS user_name,
    'status_changed'::text AS action,
    t.id    AS entity_id,
    'task'::text  AS entity_type,
    te.created_at AS occurred_at
FROM task_events te
JOIN task_event_comments tec ON tec.event = te.id
JOIN users u ON u.id = tec."user"
JOIN tasks t ON t.id = te.task
JOIN sprints s ON s.id = t.sprint
WHERE s.project   = $1
  AND te.type     = 'comment'
  AND te.deleted_at IS NULL
  AND tec.deleted_at IS NULL
ORDER BY te.created_at DESC
LIMIT 10;

-- name: GetProjectSprintMetrics :many
SELECT
    s.id,
    s.name,
    s.start_date,
    s.end_date,
    (SELECT count(*) FROM tasks t0
     WHERE t0.sprint = s.id AND t0.deleted_at IS NULL) AS tasks_count,
    count(*) OVER() AS total_count
FROM sprints s
WHERE s.project    = $1
  AND s.deleted_at IS NULL
  AND ($2::uuid IS NULL OR s.id = $2)
ORDER BY s.start_date DESC
LIMIT  $3
OFFSET $4;

-- name: GetProjectTaskTimeSeries :many
WITH periods AS (
    SELECT
        period::date                                                 AS period_start,
        (period + $3::interval - interval '1 day')::date            AS period_end,
        period                                                       AS period_ts,
        (period + $3::interval)                                      AS next_period_ts
    FROM generate_series($1::timestamptz, $2::timestamptz, $3::interval) AS period
),
global_default AS (
    SELECT id FROM statuses WHERE is_default = true LIMIT 1
)
SELECT
    p.period_start::text AS period_start,
    p.period_end::text   AS period_end,
    (SELECT count(*) FROM tasks t0
     JOIN sprints sp0 ON sp0.id = t0.sprint
     WHERE sp0.project = $4
       AND t0.deleted_at IS NULL
       AND t0.created_at >= p.period_ts
       AND t0.created_at <  p.next_period_ts) AS created,
    (SELECT count(*) FROM tasks t0
     JOIN sprints sp0 ON sp0.id = t0.sprint
     WHERE sp0.project = $4
       AND t0.deleted_at IS NULL
       AND t0.updated_at >= p.period_ts
       AND t0.updated_at <  p.next_period_ts
       AND NOT EXISTS (
           SELECT 1 FROM global_default gd WHERE t0.status = gd.id
       )) AS completed
FROM periods p
ORDER BY p.period_start;

-- name: GetProjectTeamActivity :many
SELECT
    u.id   AS user_id,
    u.name,
    u.email,
    r.name AS role,
    (SELECT count(*)
     FROM task_assignees ta0
     JOIN tasks t0 ON t0.id = ta0.task_id
     JOIN sprints s0 ON s0.id = t0.sprint
     WHERE ta0.user_id = u.id
       AND s0.project  = $1
       AND t0.deleted_at IS NULL
       AND ($2::timestamptz IS NULL OR ta0.created_at >= $2)
       AND ($3::timestamptz IS NULL OR ta0.created_at <= $3)) AS assigned_tasks_count
FROM project_members pm
JOIN users u ON u.id = pm."user"
JOIN project_roles r ON r.id = pm.role
WHERE pm.project    = $1
  AND pm.deleted_at IS NULL
  AND pm.status     = 'active'
ORDER BY u.name;
