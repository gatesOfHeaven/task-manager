package loglib

import (
	"os"

	"github.com/rs/zerolog"
)

var Logger zerolog.Logger

func Init() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	Logger = zerolog.New(os.Stdout).
		With().
		Timestamp().
		Logger()
}
