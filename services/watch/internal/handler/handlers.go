package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/st4pasha/YouTube-Clone/services/watch/internal/models"
)

func handleGetVideos(w http.ResponseWriter, r *http.Request) {

	var videos []models.Video

	client := getClient()

	req, err := http.NewRequest("GET", "http://localhost:8081/app/v1/videos", nil)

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

	if err := writeJSON(videos, w); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func handleGetVideosChannel(w http.ResponseWriter, r *http.Request) {

	var videos []models.Video

	client := getClient()

	channelID := chi.URLParam(r, "channel_id")

	path := "http://localhost:8081/app/v1/videos/channel/" + channelID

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

	if err := writeJSON(videos, w); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func handleGetVideo(w http.ResponseWriter, r *http.Request) {

	var video models.Video

	client := getClient()

	videoID := chi.URLParam(r, "video_id")

	path := "http://localhost:8081/app/v1/videos/" + videoID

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

	if err := writeJSON(video, w); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func handleLikeVideo(w http.ResponseWriter, r *http.Request) {

	var sucess bool

	client := getClient()

	videoID := chi.URLParam(r, "video_id")

	path := "http://localhost:8081/app/v1/videos/like/" + videoID

	req, err := http.NewRequest("POST", path, nil)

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

	if err := json.NewDecoder(resp.Body).Decode(&sucess); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if !sucess {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	w.WriteHeader(201)

	if err := writeJSON(sucess, w); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func handleSubscribeChannel(w http.ResponseWriter, r *http.Request) {

	var sucess bool

	channelID := chi.URLParam(r, "channel_id")

	client := getClient()

	path := "http://localhost:8081/app/v1/channels/subscribe/" + channelID

	req, err := http.NewRequest("POST", path, nil)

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

	if err := json.NewDecoder(resp.Body).Decode(&sucess); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if !sucess {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	w.WriteHeader(201)

	if err := writeJSON(sucess, w); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
func handleStatus(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func RegisterHandlers() *chi.Mux {
	chi := chi.NewRouter()

	chi.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173"},
		AllowedMethods: []string{"GET", "POST", "DELETE"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
	}))

	chi.Get("/status", handleStatus)

	// Watch
	chi.Get("/app/v1/watch", handleGetVideos)
	chi.Get("/app/v1/watch/channel/{channel_id}", handleGetVideosChannel)
	chi.Get("/app/v1/watch/video/{video_id}", handleGetVideo)
	chi.Post("/app/v1/watch/likes/{video_id}", handleLikeVideo)
	chi.Post("/app/v1/watch/subscribe/{channel_id}", handleSubscribeChannel)

	return chi

}

func writeJSON(v any, w http.ResponseWriter) error {
	return json.NewEncoder(w).Encode(v)
}

func getClient() *http.Client {
	client := http.Client{Timeout: 10 * time.Second}

	return &client
}
