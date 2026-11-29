package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/st4pasha/YouTube-Clone/services/watch/internal/service"
)

func handleGetVideos(w http.ResponseWriter, r *http.Request) {
	videos, err := service.GetVideos()
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(videos, w, 200); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func RegisterHandlers() *chi.Mux {
	chi := chi.NewRouter()

	chi.Get("/status", handleStatus)
	chi.Get("/app/v1/watch", handleGetVideos)

	return chi
}

func writeJSON(v any, w http.ResponseWriter, status int) error {
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(v)
}
