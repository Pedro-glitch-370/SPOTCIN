package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"SPOTCIN/backend/internal/database"
	"SPOTCIN/backend/internal/models"

	"github.com/google/uuid"
	"github.com/h2non/filetype"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

// Esse service é pra atualizar o catálogo a partir do bucket do Garage,
// que é a fonte da verdade: nenhuma réplica precisa ter os áudios no disco

// Pastas locais de onde o SeedGarage importa áudios e capas (só se existirem)
var AudioDir string
var CoverDir string

func init() {
	AudioDir = absDir("AUDIO_DIR", "devseed/audio")
	CoverDir = absDir("COVER_DIR", "devseed/covers")
}

func absDir(env, def string) string {
	dir := os.Getenv(env)
	if dir == "" {
		dir = def
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		log.Fatalf("resolvendo %s: %v", env, err)
	}
	return abs
}

// as capas ficam no bucket em covers/, com o mesmo nome do áudio (ex: "covers/Sky Tower.jpg")
const coverPrefix = "covers/"

// metadado do objeto com a duração em segundos, gravado no upload
const durationMeta = "Duration"

// CoverKey devolve a chave da capa no bucket
func CoverKey(name string) string { return coverPrefix + name }

func isCoverExtension(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".svg":
		return true
	}
	return false
}

func baseName(name string) string {
	name = path.Base(name)
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// coverURL devolve a URL da capa da faixa, ou "" se não houver
func coverURL(covers map[string]string, audioKey string) string {
	if name, ok := covers[baseName(audioKey)]; ok {
		return "/api/covers/" + url.PathEscape(name)
	}
	return ""
}

// Sincroniza o bucket com o postgre: insere áudio novo, atualiza o que mudou
// e remove do catálogo o que não está mais no bucket
func ScanDatabase(db *gorm.DB) error {
	ctx := context.Background()

	// separa os áudios das capas numa única listagem do bucket
	var audios []minio.ObjectInfo
	covers := map[string]string{} // nome sem extensão -> arquivo da capa
	for obj := range database.GarageClient.ListObjects(ctx, database.GarageBucket, minio.ListObjectsOptions{Recursive: true}) {
		if obj.Err != nil {
			// sem a lista completa não dá pra saber o que é órfão: não mexe no catálogo
			return fmt.Errorf("listando o bucket: %w", obj.Err)
		}
		switch {
		case strings.HasPrefix(obj.Key, coverPrefix):
			name := strings.TrimPrefix(obj.Key, coverPrefix)
			if isCoverExtension(name) {
				covers[baseName(name)] = name
			}
		case isAudioExtension(obj.Key):
			audios = append(audios, obj)
		}
	}

	present := make(map[string]bool, len(audios))
	for _, obj := range audios {
		present[obj.Key] = true
		if err := syncSong(ctx, db, obj, coverURL(covers, obj.Key)); err != nil {
			log.Printf("%s: %v", obj.Key, err)
		}
	}

	// remove do postgre os áudios que não tão mais no bucket
	if err := removeOrphans(db, present); err != nil {
		return fmt.Errorf("removendo órfãos: %w", err)
	}

	return nil
}

// syncSong insere ou atualiza uma única música no DB
func syncSong(ctx context.Context, db *gorm.DB, obj minio.ObjectInfo, image string) error {
	var existing models.Song
	err := db.Where("path = ?", obj.Key).First(&existing).Error // checa se o áudio já tá no postgre

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		mime, duration, err := objectAudioInfo(ctx, obj.Key)
		if err != nil {
			return err
		}
		return db.Create(&models.Song{
			ID:       uuid.NewString(),
			Path:     obj.Key,
			Title:    humanizeName(obj.Key),
			ImageURL: image,
			Size:     obj.Size,
			ModTime:  obj.LastModified,
			MimeType: mime,
			Duration: duration,
		}).Error

	case err != nil:
		return err

	case existing.Size != obj.Size || !existing.ModTime.Equal(obj.LastModified):
		// objeto mudou no bucket, atualiza metadados
		mime, duration, err := objectAudioInfo(ctx, obj.Key)
		if err != nil {
			return err
		}
		existing.Size = obj.Size
		existing.ModTime = obj.LastModified
		existing.MimeType = mime
		existing.Duration = duration
		existing.ImageURL = image
		return db.Save(&existing).Error

	case existing.ImageURL != image:
		// capa adicionada ou removida
		existing.ImageURL = image
		return db.Save(&existing).Error

	default:
		return nil
	}
}

// objectAudioInfo pega o mimetype e a duração de um áudio do bucket.
// Usa os metadados gravados no upload; se faltarem (objeto enviado por fora
// do seed), lê o próprio áudio do Garage
func objectAudioInfo(ctx context.Context, key string) (mime string, duration int, err error) {
	info, err := database.GarageClient.StatObject(ctx, database.GarageBucket, key, minio.StatObjectOptions{})
	if err != nil {
		return "", 0, err
	}
	mime = normalizeMime(info.ContentType)
	if v := userMeta(info.UserMetadata, durationMeta); v != "" && strings.HasPrefix(mime, "audio/") {
		if d, err := strconv.Atoi(v); err == nil {
			return mime, d, nil
		}
	}

	obj, err := database.GarageClient.GetObject(ctx, database.GarageBucket, key, minio.GetObjectOptions{})
	if err != nil {
		return "", 0, err
	}
	defer obj.Close()

	if !strings.HasPrefix(mime, "audio/") {
		if mime, err = detectAudioType(obj); err != nil {
			return "", 0, err
		}
		if _, err := obj.Seek(0, io.SeekStart); err != nil {
			return "", 0, err
		}
	}
	duration, err = extractDuration(obj, mime)
	if err != nil {
		log.Printf("duração de %s: %v (seguindo com 0)", key, err)
		duration = 0
	}
	return mime, duration, nil
}

// userMeta busca um metadado sem diferenciar maiúsculas
func userMeta(m map[string]string, key string) string {
	for k, v := range m {
		if strings.EqualFold(k, key) {
			return v
		}
	}
	return ""
}

// Apaga do DB as músicas cujo path não está em present
func removeOrphans(db *gorm.DB, present map[string]bool) error {
	var songs []models.Song
	if err := db.Find(&songs).Error; err != nil {
		return err
	}

	for _, s := range songs {
		if present[s.Path] {
			continue
		}
		if err := db.Delete(&s).Error; err != nil {
			log.Printf("removendo %s: %v", s.Path, err)
			continue
		}
		log.Printf("removido do DB: %s", s.Path)
	}
	return nil
}

// isAudioExtension verifica a extensão do arquivo e retorna true
// apenas para formatos de áudio suportados
func isAudioExtension(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".wav", ".mp3", ".flac", ".ogg", ".m4a", ".aac", ".aiff":
		return true
	}
	return false
}

// Lê os primeiros bytes do áudio e retorna o mimetype
func detectAudioType(r io.Reader) (string, error) {
	// 261 bytes é o máximo que a lib filetype precisa pro header
	head := make([]byte, 261)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", err
	}

	kind, err := filetype.Match(head[:n])
	if err != nil {
		return "", err
	}
	if kind == filetype.Unknown {
		return "", errors.New("tipo desconhecido")
	}
	if !strings.HasPrefix(kind.MIME.Value, "audio/") {
		return kind.MIME.Value, fmt.Errorf("não é áudio: %s", kind.MIME.Value)
	}
	return normalizeMime(kind.MIME.Value), nil
}

// Converte MIMEs legados com prefixo "x-" pro padrão atual (ex: audio/x-wav -> audio/wav)
func normalizeMime(m string) string {
	switch m {
	case "audio/x-wav":
		return "audio/wav"
	case "audio/x-flac":
		return "audio/flac"
	case "audio/x-aiff":
		return "audio/aiff"
	}
	return m
}

// Transforma o nome do arquivo num título legível:
// remove a extensão, troca "_" e "-" por espaço e capitaliza cada palavra
func humanizeName(key string) string {
	filename := path.Base(key)
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	if base == "" {
		return base
	}

	base = strings.NewReplacer("_", " ", "-", " ").Replace(base)
	words := strings.Fields(base)
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}

	return strings.Join(words, " ")
}