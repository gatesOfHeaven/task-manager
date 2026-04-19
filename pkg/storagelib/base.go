package storagelib

import (
	"task-manager/pkg/envlib"
	"task-manager/pkg/loglib"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Client is used for internal operations (download, delete, etc.).
var Client *minio.Client

// PresignClient is used for generating presigned URLs. When MINIO_PUBLIC_ENDPOINT
// is set it is initialized with that endpoint so signatures include the public host,
// making presigned URLs directly usable by browsers.
var PresignClient *minio.Client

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

	presignEndpoint := cfg.PublicEndpoint()
	if presignEndpoint == "" {
		presignEndpoint = cfg.Endpoint()
	}
	presignClient, err := minio.New(presignEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey(), cfg.SecretKey(), ""),
		Secure: cfg.UseSSL(),
		Region: cfg.Region(),
	})
	if err != nil {
		loglib.Logger.Fatal().Err(err).Msg("failed to init minio presign client")
	}
	PresignClient = presignClient
}
