package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/dto"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/serivce"
)

func HandleCreateVideo(w http.ResponseWriter, r *http.Request) {
	var createVideoDTO dto.CreateVideoDTO

	channelID := chi.URLParam(r, "channel_id")

	channelIDInt, err := strconv.Atoi(channelID)

	if err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	exists, err := serivce.CheckExistsChannel(channelIDInt)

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

	video, err := serivce.CreateVideo(createVideoDTO.Title, createVideoDTO.Description, channelIDInt)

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
	videoID := chi.URLParam(r, "channel_id")

	videoIDInt, err := strconv.Atoi(videoID)

	if err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	err = serivce.LikeVideo(videoIDInt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Bad Request Error", http.StatusBadRequest)
			return
		}

		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(201)

}

func HandleGetVideosChannel(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channel_id")

	channelIDInt, err := strconv.Atoi(channelID)

	if err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	videos, err := serivce.GetVideosChannel(channelIDInt)

	if err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(videos, w); err != nil {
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

	video, err := serivce.GetVideo(videoIDInt)

	if err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(video, w); err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}
}

func HandleGetVideos(w http.ResponseWriter, r *http.Request) {
	videos, err := serivce.GetVideos()

	if err != nil {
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

	if err := serivce.DeleteVideo(videoIDInt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Bad Request Error", http.StatusBadRequest)
			return
		}

		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}
}

func writeJSON(v any, w http.ResponseWriter) error {
	return json.NewEncoder(w).Encode(v)
}
