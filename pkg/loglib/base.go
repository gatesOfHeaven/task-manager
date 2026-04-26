package loglib

import (
	"os"

	"task-manager/pkg/envlib"

	"github.com/rs/zerolog"
)

var Logger zerolog.Logger

func Init() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	level, err := zerolog.ParseLevel(envlib.AppConfig.LOG_LEVEL)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	Logger = zerolog.New(os.Stdout).
		With().
		Timestamp().
		Logger()
}
