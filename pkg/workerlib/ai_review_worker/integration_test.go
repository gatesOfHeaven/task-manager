package ai_review_worker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"task-manager/internal/db"
	"task-manager/pkg/dblib"
	"task-manager/pkg/redislib"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	redis_client "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

type mockPipeline struct {
	runFunc func(ctx context.Context, input Input) (Result, error)
}

func (m mockPipeline) Run(ctx context.Context, input Input) (Result, error) {
	return m.runFunc(ctx, input)
}

func TestAIReviewWorker_EndToEnd(t *testing.T) {
	ctx := context.Background()

	t.Log("setting up test infrastructure")
	pgURL, redisAddr, cleanup := setupIntegrationInfra(t)
	fmt.Println(pgURL)
	fmt.Println(redisAddr)
	defer cleanup()

	t.Log("wiring test clients")
	pool := setupIntegrationClients(t, pgURL, redisAddr)

	t.Log("running database migrations")
	runMigrations(t, pgURL)

	t.Log("seeding test fixture")
	fixture := seedAIReviewFixture(t, ctx, pool)

	handler := Handler{
		Pipeline: mockPipeline{
			runFunc: func(ctx context.Context, input Input) (Result, error) {
				require.Equal(t, int32(123), input.RepositoryID)
				require.Equal(t, int32(1), input.MergeRequestIID)

				return Result{
					Summary: "mock summary",
					Comments: []Comment{
						{
							FilePath: "main.go",
							Line:     10,
							Comment:  "mock comment",
						},
					},
				}, nil
			},
		},
		Persister: NewSQLCPersister(),
		Retry:     DefaultRetryPolicy{},
	}

	t.Log("executing review job")
	err := handler.handleReviewJob(ctx, Job{
		Type: JobTypeAIReview,
		PRID: fixture.PRID,
	})
	require.NoError(t, err)

	t.Log("verifying generated review and comments")
	review := mustGetPRReviewByPR(t, ctx, fixture.PRID)
	require.Equal(t, "mock summary", review.Summary.String)
	require.Equal(t, db.PrReviewAuthorType("ai"), review.AuthorType)
	require.True(t, review.Summary.Valid)

	commentCount := mustCountPRCommentsByReview(t, ctx, review.ID.String())
	require.Equal(t, int64(1), commentCount)

	t.Log("executing backfill job")
	err = handler.handleEventBackfill(ctx, Job{
		Type:     EventJobTypeBackfillPRReview,
		ReviewID: review.ID.String(),
		PRID:     fixture.PRID,
		Attempt:  0,
	})
	require.NoError(t, err)

	t.Log("verifying backfill event was stored")
	reviewAfterBackfill := mustGetPRReviewByID(t, ctx, review.ID.String())
	require.True(t, reviewAfterBackfill.Event.Valid)
	require.NotEmpty(t, reviewAfterBackfill.Event.String())
	t.Logf("review event: %s", reviewAfterBackfill.Event.String())
}

func setupIntegrationInfra(t *testing.T) (string, string, func()) {
	t.Helper()

	ctx := context.Background()

	t.Log("starting postgres container")
	pgC, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("task_manager"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(2*time.Minute),
		),
	)
	require.NoError(t, err)

	t.Log("starting redis container")
	redisC, err := redis.Run(ctx,
		"redis:7-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").
				WithStartupTimeout(2*time.Minute),
		),
	)
	require.NoError(t, err)

	t.Log("reading container connection strings")
	pgURL, err := pgC.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	redisAddr, err := redisC.ConnectionString(ctx)
	require.NoError(t, err)

	cleanup := func() {
		t.Log("terminating redis container")
		_ = redisC.Terminate(ctx)
		t.Log("terminating postgres container")
		_ = pgC.Terminate(ctx)
	}

	return pgURL, redisAddr, cleanup
}

func setupIntegrationClients(t *testing.T, pgURL, redisAddr string) *pgxpool.Pool {
	t.Helper()

	t.Log("creating postgres pool")
	config, err := pgxpool.ParseConfig(pgURL)
	require.NoError(t, err)
	dblib.RegisterEnums(config)
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	require.NoError(t, err)

	t.Log("configuring global db connection")
	dblib.DbCtx = pool

	t.Log("creating redis client")
	opts, err := redis_client.ParseURL(redisAddr)
	require.NoError(t, err)
	redislib.Client = redis_client.NewClient(opts)

	return pool
}

func runMigrations(t *testing.T, pgURL string) {
	t.Helper()

	ctx := context.Background()

	t.Log("creating migration database connection")
	pool, err := pgxpool.New(ctx, pgURL)
	require.NoError(t, err)
	defer pool.Close()

	rootDir := projectRootDir(t)

	sqlFiles := []string{
		".sql/migrations/000001_init_schema.up.sql",
		".sql/migrations/000002_add_user_password.up.sql",
		".sql/migrations/000003_add_email_verified.up.sql",
		".sql/migrations/000004_add_org_invites.up.sql",
		".sql/migrations/000005_granular_org_permissions.up.sql",
		".sql/migrations/000006_project_roles_and_permissions.up.sql",
		".sql/migrations/000007_repository_permissions_and_githost.up.sql",
		".sql/migrations/000008_tags_statuses_ownership.up.sql",
		".sql/migrations/000009_add_org_manage_tags_permission.up.sql",
		".sql/migrations/000010_add_org_manage_status_permission.up.sql",
		".sql/migrations/000011_status_preferences.up.sql",
		".sql/migrations/000012_task_attachments.up.sql",
		".sql/migrations/000013_task_tag_dates.up.sql",
		".sql/migrations/000014_task_short_id.up.sql",
		".sql/migrations/000015_task_events.up.sql",
		".sql/migrations/000016_task_attachments_size_indexes.up.sql",
		".sql/migrations/000017_make-event-column-nullable.up.sql",
		".sql/migrations/000018_add-pr-column-to-reviews.up.sql",
		".sql/migrations/000019_repository_nullable_secret.up.sql",
		".sql/migrations/000020_oauth_accounts_cleanup.up.sql",
		".sql/migrations/000021_repositories_soft_delete_unique.up.sql",
		".sql/migrations/000022_add_branch_columns.up.sql",
		".sql/migrations/000023_add_repository_default_branch.up.sql",
		".sql/migrations/000024_rename_branch_add_target_branch.up.sql",
		".sql/migrations/000025_add_pull_request_description.up.sql",
		".sql/migrations/000026_add_project_pr_permissions.up.sql",
	}

	for _, relPath := range sqlFiles {
		t.Logf("applying migration: %s", relPath)

		content, err := os.ReadFile(filepath.Join(rootDir, relPath))
		require.NoError(t, err)

		_, err = pool.Exec(ctx, string(content))
		require.NoError(t, err)
	}
}

func seedAIReviewFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool) seededFixture {
	t.Helper()

	q := db.New(dblib.DbCtx)

	userID := mustInsertUser(t, ctx, q)
	orgID := mustInsertOrganization(t, ctx, q, userID)
	roleID := mustInsertOrganizationRole(t, ctx, pool, orgID)
	projectID := mustInsertProject(t, ctx, q, orgID, userID, roleID)
	repoID := mustInsertRepository(t, ctx, q, projectID, userID)
	statusID := mustInsertStatus(t, ctx, q, userID, orgID)
	taskID := mustInsertTask(t, ctx, q, userID, statusID)
	PRID := mustInsertPullRequest(t, ctx, q, repoID, userID, taskID)

	_ = projectID

	return seededFixture{PRID: PRID}
}

type seededFixture struct {
	PRID string
}

func projectRootDir(t *testing.T) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok, "failed to resolve caller file path")

	dir := filepath.Dir(file)

	for {
		if filepath.Base(dir) == "task-manager" {
			return dir
		}

		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent, "failed to locate task-manager project root")
		dir = parent
	}
}

func mustUUID(t *testing.T, value string) pgtype.UUID {
	t.Helper()

	var id pgtype.UUID
	require.NoError(t, id.Scan(value))
	return id
}

func mustTimestamptz(t *testing.T, tm time.Time) pgtype.Timestamptz {
	t.Helper()

	return pgtype.Timestamptz{
		Time:  tm,
		Valid: true,
	}
}

func mustGetPRReviewByPR(t *testing.T, ctx context.Context, PRID string) db.PrReview {
	t.Helper()

	q := db.New(dblib.DbCtx)
	review, err := q.GetPRReviewByPR(ctx, mustUUID(t, PRID))
	require.NoError(t, err)
	return review
}

func mustGetPRReviewByID(t *testing.T, ctx context.Context, reviewID string) db.PrReview {
	t.Helper()

	q := db.New(dblib.DbCtx)
	review, err := q.GetPRReviewByID(ctx, mustUUID(t, reviewID))
	require.NoError(t, err)
	return review
}

func mustCountPRCommentsByReview(t *testing.T, ctx context.Context, reviewID string) int64 {
	t.Helper()

	q := db.New(dblib.DbCtx)
	count, err := q.CountPRCommentsByReview(ctx, mustUUID(t, reviewID))
	require.NoError(t, err)
	return count
}

func mustInsertUser(t *testing.T, ctx context.Context, q *db.Queries) string {
	t.Helper()

	user, err := q.CreateUser(ctx, db.CreateUserParams{
		ID:    uuidFromInt(1),
		Name:  "Test User",
		Email: "test@example.com",
	})
	require.NoError(t, err)
	return user.ID.String()
}

func mustInsertOrganizationRole(t *testing.T, ctx context.Context, pool *pgxpool.Pool, orgID string) string {
	t.Helper()

	const roleSQL = `
insert into organization_roles (
	organization,
	name,
	org_permissions,
	members_permissions,
	roles_permissions
)
values (
	$1,
	'Admin',
	ARRAY['org:read', 'org:update', 'org:delete']::org_permission[],
	ARRAY['members:invite','members:update','members:delete']::org_members_permission[],
	ARRAY['roles:create', 'roles:update', 'roles:delete']::org_roles_permission[]
)
returning id;
`

	var roleID string
	err := pool.QueryRow(ctx, roleSQL, mustParseUUID(orgID)).Scan(&roleID)
	require.NoError(t, err)

	return roleID
}

func mustInsertOrganization(t *testing.T, ctx context.Context, q *db.Queries, ownerID string) string {
	t.Helper()

	org, err := q.CreateOrganization(ctx, db.CreateOrganizationParams{
		Owner:       mustParseUUID(ownerID),
		Name:        "Test Org",
		Description: nullString("Test Org"),
	})
	require.NoError(t, err)
	return org.ID.String()
}

func mustInsertProject(t *testing.T, ctx context.Context, q *db.Queries, orgID string, ownerID string, roleID string) string {
	t.Helper()

	ownerMember, err := q.CreateOrganizationMember(ctx, db.CreateOrganizationMemberParams{
		Organization: mustParseUUID(orgID),
		User:         mustParseUUID(ownerID),
		Role:         mustParseUUID(roleID),
		Status:       db.MemberStatusActive,
	})
	require.NoError(t, err)

	project, err := q.CreateProject(ctx, db.CreateProjectParams{
		Organization: mustParseUUID(orgID),
		Owner:        ownerMember.ID,
		Name:         "Test Project",
		Description:  nullString("Test Project"),
		Code:         "TP",
	})
	require.NoError(t, err)
	return project.ID.String()
}

func mustInsertRepository(t *testing.T, ctx context.Context, q *db.Queries, projectID string, ownerID string) string {
	t.Helper()

	repo, err := q.CreateRepository(ctx, db.CreateRepositoryParams{
		Project:         mustParseUUID(projectID),
		GithostType:     db.GithostTypeGitlab,
		GithostUrl:      "https://gitlab.example.com",
		InternalID:      123,
		Name:            "repo",
		SecretKey:       pgtype.Text{String: "secret", Valid: true},
		SecretExpiresAt: mustTimestamptz(t, time.Now().Add(time.Hour)),
	})
	require.NoError(t, err)
	_ = ownerID
	return repo.ID.String()
}

func mustInsertStatus(t *testing.T, ctx context.Context, q *db.Queries, userID string, orgID string) string {
	t.Helper()

	status, err := q.CreateOrgStatus(ctx, db.CreateOrgStatusParams{
		Organization: mustParseUUID(orgID),
		Name:         "Open",
		Description:  nullString("Open"),
	})
	require.NoError(t, err)
	_ = userID
	return status.ID.String()
}

func mustInsertTask(t *testing.T, ctx context.Context, q *db.Queries, userID string, statusID string) string {
	t.Helper()

	task, err := q.CreateTask(ctx, db.CreateTaskParams{
		Sprint:      nullUUID(),
		Parent:      nullUUID(),
		CreatedBy:   mustParseUUID(userID),
		Title:       "Test Task",
		Status:      mustParseUUID(statusID),
		Description: nullString("Task"),
		TagID:       nullUUID(),
		StartDate:   nullDate(),
		EndDate:     nullDate(),
		TaskNumber:  nullInt32(),
	})
	require.NoError(t, err)
	return task.ID.String()
}

func mustInsertPullRequest(t *testing.T, ctx context.Context, q *db.Queries, repoID string, userID string, taskID string) string {
	t.Helper()

	err := q.CreatePullRequest(ctx, db.CreatePullRequestParams{
		Repository:       mustParseUUID(repoID),
		ExternalPrNumber: 1,
		Author:           mustParseUUID(userID),
		Task:             mustParseUUID(taskID),
		Name:             "Test PR",
		State:            "opened",
		SourceBranch:     "feature/test-branch",
		TargetBranch:     "main",
	})
	require.NoError(t, err)
	pr, err := q.GetPullRequestByRepositoryAndNumber(ctx, db.GetPullRequestByRepositoryAndNumberParams{
		Repository:       mustParseUUID(repoID),
		ExternalPrNumber: 1,
	})
	require.NoError(t, err)
	return pr.ID.String()
}

func uuidFromInt(n int) pgtype.UUID {
	var id pgtype.UUID
	_ = id.Scan(fmt.Sprintf("00000000-0000-0000-0000-%012d", n))
	return id
}

func mustParseUUID(v string) pgtype.UUID {
	var id pgtype.UUID
	_ = id.Scan(v)
	return id
}

func nullString(v string) pgtype.Text {
	return pgtype.Text{String: v, Valid: true}
}

func nullUUID() pgtype.UUID {
	return pgtype.UUID{}
}

func nullDate() pgtype.Date {
	return pgtype.Date{}
}

func nullInt32() pgtype.Int4 {
	return pgtype.Int4{}
}
