package dblib

import "task-manager/internal/db"

func Queries() *db.Queries {
	return db.New(DbCtx)
}