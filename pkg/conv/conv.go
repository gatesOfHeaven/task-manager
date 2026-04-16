package conv

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// ParseUUID scans a UUID string into pgtype.UUID.
func ParseUUID(s string) (pgtype.UUID, error) {
	var id pgtype.UUID
	return id, id.Scan(s)
}

// UUIDToString formats a pgtype.UUID as a lowercase hyphenated string.
func UUIDToString(u pgtype.UUID) string {
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// NullText returns a pgtype.Text from a string (empty string → invalid/null).
func NullText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

// NullUUID returns a pgtype.UUID from a string (empty string → invalid/null).
func NullUUID(s string) pgtype.UUID {
	if s == "" {
		return pgtype.UUID{}
	}
	id, err := ParseUUID(s)
	if err != nil {
		return pgtype.UUID{}
	}
	return id
}
