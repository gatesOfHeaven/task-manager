package envlib

import (
	"path/filepath"
	"runtime"
	"task-manager/pkg/loglib"
)

var rootDir string

func loadPaths() {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		loglib.Logger.Fatal().Msg("cannot get runtime caller")
	}

	rootDir = filepath.Dir(filepath.Dir(filepath.Dir(filename)))
}
