package loglib

type CustomFastHttpLogger struct{}

func (cl *CustomFastHttpLogger) Printf(format string, args ...interface{}) {
	Logger.Info().Msgf(format, args...)
}