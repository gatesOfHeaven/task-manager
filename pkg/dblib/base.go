package dblib

import (
	"context"
	"task-manager/pkg/loglib"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DbCtx *pgxpool.Pool

func Init() {
	conn, err := pgxpool.New(context.Background(), "postgresql://postgres:password@postgres:5432/ai_platform")
	if err != nil {
		loglib.Logger.Fatal().Err(err).Msg("Failed to connect to database")
	}
	DbCtx = conn
}
