package handlers

import (
	"net/http"
	"path/filepath"

	"SPOTCIN/backend/internal/services"
)

// GetCover serve a imagem de capa pelo nome do arquivo
func GetCover(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	// só o nome do arquivo, sem caminho, para não sair da pasta de capas
	if name == "" || name != filepath.Base(name) || name == "." || name == ".." {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, filepath.Join(services.CoverDir, name))
}
