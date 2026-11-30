package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/dto"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/serivce"
)

func handleCreateVideo(w http.ResponseWriter, r *http.Request) {
	var createVideoDTO dto.CreateVideoDTO

	if err := json.NewDecoder(r.Body).Decode(&createVideoDTO); err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	if err := createVideoDTO.Valid(); err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	video, err := serivce.CreateVideo(createVideoDTO.Title, createVideoDTO.Description)

	if err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(201)

	if err := writeJSON(video, w); err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

}

func RegisterHandlers() *chi.Mux {
	router := chi.NewRouter()

	router.Post("/video/{channel_id}", handleCreateVideo)

	return router
}

func writeJSON(v any, w http.ResponseWriter) error {
	return json.NewEncoder(w).Encode(v)
}
