package handlers

import (
	"net/http"
	"path"

	"github.com/minio/minio-go/v7"

	"SPOTCIN/backend/internal/database"
	"SPOTCIN/backend/internal/services"
)

// GetCover serve a imagem de capa pelo nome do arquivo, lendo do Garage
func GetCover(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	// só o nome do arquivo, sem caminho
	if name == "" || name != path.Base(name) || name == "." || name == ".." {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	obj, err := database.GarageClient.GetObject(r.Context(), database.GarageBucket, services.CoverKey(name), minio.GetObjectOptions{})
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer obj.Close()

	info, err := obj.Stat()
	if err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if info.ContentType != "" {
		w.Header().Set("Content-Type", info.ContentType)
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeContent(w, r, name, info.LastModified, obj)
}
