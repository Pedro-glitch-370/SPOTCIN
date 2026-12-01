package services

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"mime"
	"os"
	"path/filepath"
	"strconv"

	"github.com/minio/minio-go/v7"

	"SPOTCIN/backend/internal/database"
)

// Esse service é a ponte entre o disco local e o garage.
// É só uma importação: roda apenas onde a pasta existir, só adiciona o que
// falta no bucket e nunca apaga nada. O catálogo vem do bucket (ScanDatabase)

// SeedGarage sobe pro bucket os áudios de AudioDir e as capas de CoverDir que ainda não existem
func SeedGarage(ctx context.Context) error {
	if err := seedDir(ctx, AudioDir, "", isAudioExtension, audioPutOptions); err != nil {
		return err
	}
	return seedDir(ctx, CoverDir, coverPrefix, isCoverExtension, coverPutOptions)
}

// seedDir sobe os arquivos aceitos de dir pro bucket, com a chave prefix+nome
func seedDir(ctx context.Context, dir, prefix string, accept func(string) bool,
	putOptions func(path string) (minio.PutObjectOptions, error)) error {
	entries, err := os.ReadDir(dir) // lista os arquivos da pasta
	if errors.Is(err, fs.ErrNotExist) {
		slog.Info("seed: pasta local ausente, nada a importar", "dir", dir)
		return nil
	}
	if err != nil {
		return err
	}

	uploaded, skipped := 0, 0
	for _, entry := range entries {
		if entry.IsDir() || !accept(entry.Name()) {
			continue
		}
		key := prefix + entry.Name()
		abs := filepath.Join(dir, entry.Name())

		if _, err := database.GarageClient.StatObject(ctx, database.GarageBucket, key, minio.StatObjectOptions{}); err == nil {
			skipped++ // se ele já existe, pula
			continue
		}

		opts, err := putOptions(abs)
		if err != nil {
			slog.Warn("seed: arquivo ignorado", "file", key, "err", err)
			continue
		}

		// se não existe, faz o upload com ContentType correto
		if _, err := database.GarageClient.FPutObject(ctx, database.GarageBucket, key, abs, opts); err != nil {
			slog.Error("seed: falha no upload", "file", key, "err", err)
			continue
		}
		uploaded++
	}

	slog.Info("seed_garage", "dir", dir, "uploaded", uploaded, "skipped", skipped, "bucket", database.GarageBucket)
	return nil
}

// audioPutOptions detecta o mimetype e grava a duração como metadado do objeto,
// assim o scan não precisa baixar o áudio
func audioPutOptions(path string) (minio.PutObjectOptions, error) {
	f, err := os.Open(path)
	if err != nil {
		return minio.PutObjectOptions{}, err
	}
	defer f.Close()

	mimeType, err := detectAudioType(f)
	if err != nil {
		return minio.PutObjectOptions{}, err
	}
	if _, err := f.Seek(0, 0); err != nil {
		return minio.PutObjectOptions{}, err
	}
	duration, err := extractDuration(f, mimeType)
	if err != nil {
		slog.Warn("seed: sem duração", "file", path, "err", err)
		duration = 0
	}

	return minio.PutObjectOptions{
		ContentType:  mimeType,
		UserMetadata: map[string]string{durationMeta: strconv.Itoa(duration)},
	}, nil
}

func coverPutOptions(path string) (minio.PutObjectOptions, error) {
	return minio.PutObjectOptions{ContentType: mime.TypeByExtension(filepath.Ext(path))}, nil
}
