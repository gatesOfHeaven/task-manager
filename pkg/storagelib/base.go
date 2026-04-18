package storagelib

import (
	"task-manager/pkg/envlib"
	"task-manager/pkg/loglib"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var Client *minio.Client

func Init() {
	cfg := envlib.MinioConfig
	client, err := minio.New(cfg.Endpoint(), &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey(), cfg.SecretKey(), ""),
		Secure: cfg.UseSSL(),
	})
	if err != nil {
		loglib.Logger.Fatal().Err(err).Msg("failed to init minio client")
	}
	Client = client
}
