package gitlab

import (
	"strings"
	"task-manager/pkg/loglib"

	"github.com/rs/zerolog"
)

type gitlabLogger struct {
	s GitLabService
}

func (l gitlabLogger) log(level string) *zerolog.Event {
	var event *zerolog.Event
	switch strings.ToLower(level) {
	case "error":
		event = loglib.Logger.Error()
	case "warn", "warning":
		event = loglib.Logger.Warn()
	case "info":
		event = loglib.Logger.Info()
	default:
		event = loglib.Logger.Debug()
	}
	return event.
		Str("gitHost", l.s.BaseUrl).
		Int32("projectId", l.s.RepoId)
}

func logger(s GitLabService) gitlabLogger             { return gitlabLogger{s: s} }
func (s gitlabLogger) debug() *zerolog.Event          { return s.log("debug") }
func (s gitlabLogger) info() *zerolog.Event           { return s.log("info") }
func (s gitlabLogger) warn() *zerolog.Event           { return s.log("warn") }
func (s gitlabLogger) error(err error) *zerolog.Event { return s.log("error").Err(err) }
