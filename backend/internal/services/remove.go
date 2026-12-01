package services

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"

	"SPOTCIN/backend/internal/database"
)

// RemoveSong apaga o áudio e a capa dele do bucket e atualiza o catálogo
func RemoveSong(ctx context.Context, db *gorm.DB, key string) error {
	client, bucket := database.GarageClient, database.GarageBucket

	if _, err := client.StatObject(ctx, bucket, key, minio.StatObjectOptions{}); err != nil {
		return fmt.Errorf("%q não está no bucket: %w", key, err)
	}
	if err := client.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return err
	}

	// capa com o mesmo nome, em qualquer extensão
	for obj := range client.ListObjects(ctx, bucket, minio.ListObjectsOptions{Prefix: coverPrefix + baseName(key)}) {
		if obj.Err != nil {
			return obj.Err
		}
		if baseName(obj.Key) == baseName(key) {
			if err := client.RemoveObject(ctx, bucket, obj.Key, minio.RemoveObjectOptions{}); err != nil {
				return err
			}
		}
	}

	// tira do postgre na hora, sem esperar o próximo scan
	return ScanDatabase(db)
}
