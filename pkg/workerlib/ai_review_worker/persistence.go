package ai_review_worker

import (
	"context"
	"fmt"
	"task-manager/internal/db"
	"task-manager/pkg/dblib"

	"github.com/jackc/pgx/v5/pgtype"
)

type Persister interface {
	CreatePendingReview(ctx context.Context, prID string) (string, error)
	WithTx(ctx context.Context, fn func(tx db.DBTX) error) error
	SaveSummary(ctx context.Context, tx db.DBTX, reviewID string, summary string) error
	SaveComments(ctx context.Context, tx db.DBTX, reviewID string, comments []Comment) error
	MarkCommented(ctx context.Context, tx db.DBTX, reviewID string) error

	GetPRReviewEventID(ctx context.Context, reviewID string) (string, error)
	GetPullRequestTaskID(ctx context.Context, prID string) (string, error)
	GetPullRequestReviewTarget(ctx context.Context, prID string) (db.GetPullRequestReviewTargetRow, error)
	CreateTaskEvent(ctx context.Context, tx db.DBTX, taskID string, eventType string) (string, error)
	AttachEventToPRReview(ctx context.Context, tx db.DBTX, reviewID string, eventID string) error

	GetRepositoryContextByPRID(ctx context.Context, prID string) (db.PullRequestEventContextRow, error)
}

type SQLCPersister struct {
	queries *db.Queries
}

func NewSQLCPersister() *SQLCPersister {
	return &SQLCPersister{
		queries: dblib.Queries(),
	}
}

func (p *SQLCPersister) CreatePendingReview(ctx context.Context, prID string) (string, error) {
	prUUID, err := parseUUID(prID)
	if err != nil {
		return "", err
	}

	reviewID, err := p.queries.CreatePRReview(ctx, db.CreatePRReviewParams{
		Pr:         prUUID,
		AuthorType: db.PrReviewAuthorTypeAi,
		State:      db.PrReviewStateCommented,
		Summary:    text("AI is thinking..."),
	})
	if err != nil {
		return "", err
	}

	return reviewID.String(), nil
}

func (p *SQLCPersister) WithTx(ctx context.Context, fn func(tx db.DBTX) error) error {
	tx, err := dblib.DbCtx.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (p *SQLCPersister) SaveSummary(ctx context.Context, tx db.DBTX, reviewID string, summary string) error {
	reviewUUID, err := parseUUID(reviewID)
	if err != nil {
		return err
	}

	return db.New(tx).UpdatePRReviewSummary(ctx, db.UpdatePRReviewSummaryParams{
		ID:      reviewUUID,
		Summary: text(summary),
	})
}

func (p *SQLCPersister) SaveComments(ctx context.Context, tx db.DBTX, reviewID string, comments []Comment) error {
	reviewUUID, err := parseUUID(reviewID)
	if err != nil {
		return err
	}

	q := db.New(tx)
	for _, c := range comments {
		if err := q.InsertPRComment(ctx, db.InsertPRCommentParams{
			PrReview: reviewUUID,
			FilePath: c.FilePath,
			Line:     int32(c.Line),
			Comment:  c.Comment,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (p *SQLCPersister) MarkCommented(ctx context.Context, tx db.DBTX, reviewID string) error {
	reviewUUID, err := parseUUID(reviewID)
	if err != nil {
		return err
	}

	return db.New(tx).MarkPRReviewCommented(ctx, db.MarkPRReviewCommentedParams{
		ID:    reviewUUID,
		State: db.PrReviewStateCommented,
	})
}

func (p *SQLCPersister) GetPRReviewEventID(ctx context.Context, reviewID string) (string, error) {
	reviewUUID, err := parseUUID(reviewID)
	if err != nil {
		return "", err
	}

	eventID, err := p.queries.GetPRReviewEventID(ctx, reviewUUID)
	if err != nil {
		return "", err
	}

	if !eventID.Valid {
		return "", nil
	}

	return eventID.String(), nil
}

func (p *SQLCPersister) GetPullRequestTaskID(ctx context.Context, prID string) (string, error) {
	prUUID, err := parseUUID(prID)
	if err != nil {
		return "", err
	}

	taskID, err := p.queries.GetPullRequestTaskID(ctx, prUUID)
	if err != nil {
		return "", err
	}
	if !taskID.Valid {
		return "", nil
	}

	return taskID.String(), nil
}

func (p *SQLCPersister) GetPullRequestReviewTarget(ctx context.Context, prID string) (db.GetPullRequestReviewTargetRow, error) {
	prUUID, err := parseUUID(prID)
	if err != nil {
		return db.GetPullRequestReviewTargetRow{}, err
	}
	return p.queries.GetPullRequestReviewTarget(ctx, prUUID)
}

func (p *SQLCPersister) GetRepositoryContextByPRID(ctx context.Context, prID string) (db.PullRequestEventContextRow, error) {
	id, err := parseUUID(prID)
	if err != nil {
		return db.PullRequestEventContextRow{}, err
	}
	return p.queries.PullRequestEventContext(ctx, id)
}

func (p *SQLCPersister) CreateTaskEvent(ctx context.Context, tx db.DBTX, taskID string, eventType string) (string, error) {
	taskUUID, err := parseUUID(taskID)
	if err != nil {
		return "", err
	}

	eventID, err := db.New(tx).CreateTaskEvent(ctx, db.CreateTaskEventParams{
		Task: taskUUID,
		Type: db.TaskEventType(eventType),
	})
	if err != nil {
		return "", err
	}

	return eventID.String(), nil
}

func (p *SQLCPersister) AttachEventToPRReview(ctx context.Context, tx db.DBTX, reviewID string, eventID string) error {
	reviewUUID, err := parseUUID(reviewID)
	if err != nil {
		return err
	}
	eventUUID, err := parseUUID(eventID)
	if err != nil {
		return err
	}

	return db.New(tx).AttachEventToPRReview(ctx, db.AttachEventToPRReviewParams{
		ID:    reviewUUID,
		Event: eventUUID,
	})
}

func parseUUID(value string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(value); err != nil {
		return pgtype.UUID{}, fmt.Errorf("parse uuid %q: %w", value, err)
	}
	return id, nil
}

func text(value string) pgtype.Text {
	return pgtype.Text{String: value, Valid: true}
}
