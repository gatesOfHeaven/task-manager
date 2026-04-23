// pkg/constants/constants.go
package constants

const (
	// File attachment limits
	MaxAttachmentFileSize = 15_728_640 // 15 MB in bytes

	// Error codes
	ErrorCodeInvalidPagination  = "INVALID_PAGINATION"
	ErrorCodeInvalidDateRange   = "INVALID_DATE_RANGE"
	ErrorCodeInvalidInterval    = "INVALID_INTERVAL"
	ErrorCodeMissingDateRange   = "MISSING_DATE_RANGE"
	ErrorCodeDateRangeTooLarge  = "DATE_RANGE_TOO_LARGE"
	ErrorCodeSprintNotFound     = "SPRINT_NOT_FOUND"
	ErrorCodeProjectNotFound    = "PROJECT_NOT_FOUND"
	ErrorCodeAttachmentNotFound = "ATTACHMENT_NOT_FOUND"
)