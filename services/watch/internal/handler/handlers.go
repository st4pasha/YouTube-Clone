package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/st4pasha/YouTube-Clone/services/watch/internal/models"
)

func handleGetVideos(w http.ResponseWriter, r *http.Request) {

	var videos []models.Video

	client := getClient()

	req, err := http.NewRequest("GET", "http://localhost:8081/videos", nil)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	resp, err := client.Do(req)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&videos); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(videos, w, 200); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func handleGetVideosChannel(w http.ResponseWriter, r *http.Request) {

	var videos []models.Video

	client := getClient()

	channelID := chi.URLParam(r, "channel_id")

	path := "http://localhost:8081/videos/channel/" + channelID

	req, err := http.NewRequest("GET", path, nil)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	resp, err := client.Do(req)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&videos); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(videos, w, 200); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func handleGetVideo(w http.ResponseWriter, r *http.Request) {
	var video models.Video

	client := getClient()

	videoID := chi.URLParam(r, "video_id")

	path := "http://localhost:8081/videos/" + videoID

	req, err := http.NewRequest("GET", path, nil)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	resp, err := client.Do(req)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := json.NewDecoder(resp.Body).Decode(&video); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(video, w, 200); err != nil {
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
	chi.Get("/app/v1/watch/{channel_id}", handleGetVideosChannel)
	chi.Get("/app/v1/watch/video/{video_id}", handleGetVideo)

	return chi
}

func writeJSON(v any, w http.ResponseWriter, status int) error {
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(v)
}

func getClient() *http.Client {
	client := http.Client{Timeout: 10 * time.Second}

	return &client
}
