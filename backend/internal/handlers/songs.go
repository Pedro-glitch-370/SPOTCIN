package handlers

import (
	"SPOTCIN/backend/internal/database"
	"SPOTCIN/backend/internal/services"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

// Handler pra catálogo e streaming

// ListSongs responde com a lista de músicas em JSON.
func ListSongs(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		songs, err := services.GetAllSongs(db) // chama o service que retorna todos os áudios
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(songs); err != nil {
			http.Error(w, "erro ao serializar", http.StatusInternalServerError)
		}
	}
}

// StreamSong serve o áudio pelo ID, lendo do Garage.
// ServeContent cuida de Range (206 e 416).
func StreamSong(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id") // pega o id de /api/stream/{id}

		key, mime, err := services.GetSongPath(db, id) // busca a chave/nome e o mimetype no postgre
		if err != nil {
			if errors.Is(err, services.ErrSongNotFound) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		// demonstração de faixa indisponível
		if isUnavailableSim(key) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		// rejeita chaves com ".."
		if strings.Contains(key, "..") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		// Usa o contexto da requisição (sem timeout fixo): o stream dura enquanto
		// o cliente estiver baixando e é cancelado quando ele desconecta
		obj, err := database.GarageClient.GetObject(r.Context(), database.GarageBucket, key, minio.GetObjectOptions{})
		// o obj aqui é um *minio.Object que implementa io.ReadSeeker, que permite ler dados do fluxo e mover o cursor de posição
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		defer obj.Close() // fecha o objeto no Garage ao final e libera a conexão

		info, err := obj.Stat()
		if err != nil {
			resp := minio.ToErrorResponse(err)
			if resp.Code == "NoSuchKey" {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", mime)

		var out http.ResponseWriter = w
		if isSimulatedSong(key) {
			// sem cache, senão o navegador reaproveita os bytes e esconde a oscilação
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Net-Sim", "unstable")
			out = newUnstableWriter(w, r.Context(), isStartRequest(r))
		} else {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}

		// minio.Object implementa io.ReadSeeker: o ServeContent faz Seek até o
		// início do Range e lê do Garage em streaming, sem carregar o arquivo na RAM
		http.ServeContent(out, r, key, info.LastModified, obj)
		// o fluxo é: ServeContent chama seek e read no obj, o minio-go traduz cada read em uma requisição HTTP Range pro Garage,
		// o Garage responde com os bytes daquele trecho e o minio-go entrega os bytes pro ServeContent, que escreve no ResponseWriter
	}
}

// GetSong retorna metadados de uma faixa em JSON de acordo com o contrato definido
func GetSong(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		song, err := services.GetSongByID(db, id)
		if err != nil {
			if errors.Is(err, services.ErrSongNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"erro": "track_nao_encontrada"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"erro": "internal_error"})
			return
		}

		resp := map[string]any{
			"id":        song.ID,
			"title":     song.Title,
			"duration":  song.Duration,
			"size":      song.Size,
			"mime_type": song.MimeType,
		}
		if song.ImageURL != "" {
			resp["image_url"] = song.ImageURL
		}
		writeJSON(w, http.StatusOK, resp)
	}
}