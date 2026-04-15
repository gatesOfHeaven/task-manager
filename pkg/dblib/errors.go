package dblib

import (
	"errors"

	"github.com/jackc/pgx/v5"
)

func NoRowsErr(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
