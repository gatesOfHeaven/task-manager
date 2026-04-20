package dblib

import (
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ParseDate parses a "YYYY-MM-DD" string into pgtype.Date (empty string → null).
func ParseDate(s string) (pgtype.Date, error) {
	if s == "" {
		return pgtype.Date{}, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return pgtype.Date{}, err
	}
	var d pgtype.Date
	return d, d.Scan(t)
}

// ParseUUID scans a UUID string into pgtype.UUID.
func ParseUUID(s string) (pgtype.UUID, error) {
	var id pgtype.UUID
	return id, id.Scan(s)
}

// NullText returns a pgtype.Text from a string (empty string → invalid/null).
func NullText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

// NullInt4 returns a pgtype.Int4 from an int32 (0 → invalid/null).
func NullInt4(i int32) pgtype.Int4 {
	if i == 0 {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: i, Valid: true}
}

// ParseTimestamp scans a timestamp string into pgtype.Timestamptz.
func ParseTimestamp(s string) (pgtype.Timestamptz, error) {
	var t pgtype.Timestamptz
	return t, t.Scan(s)
}

// ParseUTCTimestampToLocal parses UTC date/datetime input and converts it to local timezone.
func ParseUTCTimestampToLocal(s string) (pgtype.Timestamptz, error) {
	value := strings.TrimSpace(s)
	if value == "" {
		return pgtype.Timestamptz{}, fmt.Errorf("empty timestamp")
	}

	var (
		parsed time.Time
		err    error
	)

	// RFC3339 timestamps with timezone info are treated as UTC input.
	parsed, err = time.Parse(time.RFC3339Nano, value)
	if err != nil {
		parsed, err = time.Parse(time.RFC3339, value)
	}

	// Support date-only input as midnight UTC.
	if err != nil {
		parsed, err = time.ParseInLocation("2006-01-02", value, time.UTC)
	}

	if err != nil {
		return pgtype.Timestamptz{}, err
	}

	localTime := parsed.In(time.Local)
	var t pgtype.Timestamptz
	return t, t.Scan(localTime)
}
