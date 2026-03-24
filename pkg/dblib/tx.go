package dblib

import (
	"context"
	"task-manager/internal/db"
	"task-manager/pkg/loglib"
)

func Transaction[T any](ctx context.Context, operation string, callback func(*db.Queries) (T, error)) (T, error) {
	committed := false
	tx, err := DbCtx.Begin(ctx)
	if err != nil {
		loglib.Logger.Error().
			Err(err).
			Str("operation", operation).
			Msg("Failed to begin transaction")
		var zero T
		return zero, err
	}

	defer func() {
		if r := recover(); r != nil {
			if !committed {
				_ = tx.Rollback(ctx)
			}
			panic(r)
		}
	}()

	result, err := callback(db.New(tx))
	if err != nil {
		loglib.Logger.Error().
			Err(err).
			Str("operation", operation).
			Msg("Transaction callback returned an error")
		return result, err
	}

	if err := tx.Commit(ctx); err != nil {
		loglib.Logger.Error().
			Err(err).
			Str("operation", operation).
			Msg("Failed to commit transaction")
		return result, err
	}
	committed = true

	loglib.Logger.Debug().
		Str("operation", operation).
		Msg("Transaction committed successfully")
	return result, nil
}