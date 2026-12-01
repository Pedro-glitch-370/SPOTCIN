package services

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/minio/minio-go/v7"

	"SPOTCIN/backend/internal/database"
)

// Esse service é a ponte entre o disco local e o garage

// SeedGarage sobe pro bucket os arquivos de AudioDir que ainda não existem
func SeedGarage(ctx context.Context) error {
	entries, err := os.ReadDir(AudioDir) // lista os arquivos do AudioDir
	if err != nil {
		return err
	}

	uploaded, skipped := 0, 0
	for _, entry := range entries {
		if entry.IsDir() || !isAudioExtension(entry.Name()) {
			continue
		}
		key := entry.Name()
		abs := filepath.Join(AudioDir, key)

		if _, err := database.GarageClient.StatObject(ctx, database.GarageBucket, key, minio.StatObjectOptions{}); err == nil {
			skipped++ // se ele já existe, pula
			continue
		}

		mime, err := detectAudioType(abs) // se não existe, detecta o mimetype
		if err != nil {
			slog.Warn("seed: tipo desconhecido", "file", key, "err", err)
			continue
		}
		
		// se não existe, faz o upload com ContentType correto
		_, err = database.GarageClient.FPutObject(ctx, database.GarageBucket, key, abs, minio.PutObjectOptions{
			ContentType: mime,
		})
		if err != nil {
			slog.Error("seed: falha no upload", "file", key, "err", err)
			continue
		}
		uploaded++
	}

	slog.Info("seed_garage", "uploaded", uploaded, "skipped", skipped, "bucket", database.GarageBucket)
	return nil
}