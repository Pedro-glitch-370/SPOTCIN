package services

import (
	"errors"

	"SPOTCIN/backend/internal/models"

	"gorm.io/gorm"
)

// Esse service é pra ler o catálogo

// ErrSongNotFound é retornado quando o ID não existe no DB
var ErrSongNotFound = errors.New("música não encontrada")

// GetAllSongs lista todas as músicas indexadas
// É essa função que GET /api/songs usa
func GetAllSongs(db *gorm.DB) ([]models.Song, error) {
	var songs []models.Song
	if err := db.Find(&songs).Error; err != nil {
		return nil, err
	}
	return songs, nil
}

// GetSongPath busca um áudio pelo ID e retorna o nome do objeto no bucket no Garage e o mimetype dele
func GetSongPath(db *gorm.DB, id string) (absPath, mime string, err error) {
	var song models.Song
	if err := db.First(&song, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", ErrSongNotFound
		}
		return "", "", err
	}
	return song.Path, song.MimeType, nil
}

// GetSongByID busca um áudio pelo ID e retorna tudo do áudio (metadados)
// Se não existir, retorna ErrSongNotFound
// É essa função que o GET /api/songs/{id} usa
func GetSongByID(db *gorm.DB, id string) (*models.Song, error) {
	var song models.Song
	if err := db.First(&song, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSongNotFound
		}
		return nil, err
	}
	return &song, nil
}