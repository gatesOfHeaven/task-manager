package envlib

import (
	"fmt"
	"os"
	"path/filepath"
	"task-manager/lib/loglib"
)

type keysConfigType struct {
	publicAuthKey  *string
	privateAuthKey *string
}

func (c keysConfigType) GetPublicAuthKey() string {
	if c.publicAuthKey == nil {
		c.publicAuthKey = c.extractKey("public")
	}
	return *c.publicAuthKey
}

func (c keysConfigType) GetPrivateAuthKey() string {
	if c.privateAuthKey == nil {
		c.privateAuthKey = c.extractKey("private")
	}
	return *c.privateAuthKey
}

func (c keysConfigType) extractKey(keyType string) *string {
	data, err := os.ReadFile(filepath.Join(secretsDir, fmt.Sprintf("%s_auth.pem", keyType)))
	if err != nil {
		loglib.Logger.Fatal().Err(err).Msg(fmt.Sprintf("failed to read %s auth key", keyType))
	}

	key := string(data)
	loglib.Logger.Info().Msg(fmt.Sprintf("%s auth key loaded successfully", keyType))
	return &key
}
