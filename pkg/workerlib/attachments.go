package workerlib

import (
	"context"
	"task-manager/pkg/dblib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/loglib"
	"task-manager/pkg/storagelib"
	"time"

	"github.com/minio/minio-go/v7"
)

func StartAttachmentCleanup() {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		cleanupStaleAttachments()
	}
}

func cleanupStaleAttachments() {
	ctx := context.Background()
	keys, err := dblib.Queries().DeleteStalePendingAttachments(ctx)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("attachment cleanup: db error")
		return
	}
	bucket := envlib.MinioConfig.Bucket()
	for _, key := range keys {
		if err := storagelib.Client.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{}); err != nil {
			loglib.Logger.Error().Err(err).Str("key", key).Msg("attachment cleanup: failed to remove object")
		}
	}
	if len(keys) > 0 {
		loglib.Logger.Info().Int("count", len(keys)).Msg("attachment cleanup: removed stale attachments")
	}
}
