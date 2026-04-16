package dblib

import "github.com/jackc/pgx/v5/pgtype"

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
