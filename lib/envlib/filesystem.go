package envlib

import (
	"path/filepath"
	"runtime"
	"task-manager/lib/loglib"
)

var rootDir string
var secretsDir string

func loadPaths() {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		loglib.Logger.Fatal().Msg("cannot get runtime caller")
	}

	rootDir = filepath.Dir(filepath.Dir(filepath.Dir(filename)))
	secretsDir = filepath.Join(rootDir, ".secrets")
}
