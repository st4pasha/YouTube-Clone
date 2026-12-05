package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/dto"
	service "github.com/st4pasha/YouTube-Clone/services/studio/internal/video/serivce"
)

func HandleCreateVideo(w http.ResponseWriter, r *http.Request) {
	var createVideoDTO dto.CreateVideoDTO

	channelID := chi.URLParam(r, "channel_id")

	channelIDInt, err := strconv.Atoi(channelID)

	if err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	exists, err := service.CheckExistsChannel(channelIDInt)

	if err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	if !exists {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&createVideoDTO); err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	if err := createVideoDTO.Valid(); err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	video, err := service.CreateVideo(createVideoDTO.Title, createVideoDTO.Description, channelIDInt)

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

func HandleLikeVideo(w http.ResponseWriter, r *http.Request) {

	var sucess bool = true

	videoID := chi.URLParam(r, "video_id")

	videoIDInt, err := strconv.Atoi(videoID)

	if err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	err = service.LikeVideo(videoIDInt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Bad Request Error", http.StatusBadRequest)
			return
		}

		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(201)

	if err := writeJSON(sucess, w); err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

}

func HandleGetVideo(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "video_id")

	videoIDInt, err := strconv.Atoi(videoID)

	if err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	video, err := service.GetVideo(videoIDInt)

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Status Not Found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(video, w); err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}
}

func HandleGetVideosChannel(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channel_id")

	channelIDInt, err := strconv.Atoi(channelID)

	if err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	videos, err := service.GetVideosChannel(channelIDInt)

	if err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(videos, w); err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

}

func HandleGetVideos(w http.ResponseWriter, r *http.Request) {
	videos, err := service.GetVideos()

	if err != nil {

		if err == sql.ErrNoRows {
			http.Error(w, "Bad Request Error", http.StatusBadRequest)
			return
		}

		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(videos, w); err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}
}

func HandelDeleteVideo(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "video_id")

	videoIDInt, err := strconv.Atoi(videoID)

	if err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	if err := service.DeleteVideo(videoIDInt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Bad Request Error", http.StatusBadRequest)
			return
		}

		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(204)
}

func writeJSON(v any, w http.ResponseWriter) error {
	return json.NewEncoder(w).Encode(v)
}
