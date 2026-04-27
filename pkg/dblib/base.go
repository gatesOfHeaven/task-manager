package dblib

import (
	"context"
	"fmt"
	"os"
	"task-manager/pkg/envlib"
	"task-manager/pkg/loglib"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var DbCtx *pgxpool.Pool

var enumTypes = []string{
	"org_permission",
	"org_members_permission",
	"org_roles_permission",
	"project_permission",
	"task_permission",
	"githost_type",
	"repository_permission",
	"member_status",
	"pr_review_author_type",
	"pr_review_state",
	"plugin_event_type",
	"pr_permission",
}

func Init() {
	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = envlib.DbConfig.GetConnectionString()
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		loglib.Logger.Fatal().Err(err).Msg("Failed to parse database config")
	}

	RegisterEnums(config)

	conn, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		loglib.Logger.Fatal().Err(err).Msg("Failed to connect to database")
	}

	if err := conn.Ping(ctx); err != nil {
		loglib.Logger.Fatal().Err(err).Str("dsn", dsn).Msg("Database ping failed")
	}

	loglib.Logger.Info().Msg("Database connected")
	DbCtx = conn
}

// RegisterEnums sets up AfterConnect on the given pool config to register all
// custom enum types so pgx can encode/decode them.
func RegisterEnums(config *pgxpool.Config) {
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		for _, name := range enumTypes {
			if err := registerEnum(ctx, conn, name); err != nil {
				return err
			}
		}
		return nil
	}
}

// registerEnum loads a named enum type (and its array type) from the DB and registers it
// with the connection's type map so pgx can encode/decode values correctly.
func registerEnum(ctx context.Context, conn *pgx.Conn, name string) error {
	t, err := conn.LoadType(ctx, name)
	if err != nil {
		return fmt.Errorf("load enum type %q: %w", name, err)
	}
	conn.TypeMap().RegisterType(t)

	arr, err := conn.LoadType(ctx, "_"+name)
	if err != nil {
		return fmt.Errorf("load array type %q: %w", "_"+name, err)
	}
	conn.TypeMap().RegisterType(arr)
	return nil
}
