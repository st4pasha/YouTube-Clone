package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	service "github.com/st4pasha/YouTube-Clone/services/studio/internal/video/serivce"
)

func HandleUploadsVideo(w http.ResponseWriter, r *http.Request) {

	channelID := chi.URLParam(r, "channel_id")

	if channelID == "" {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	channelIDInt, err := strconv.Atoi(channelID)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	exists, err := service.CheckExistsChannel(channelIDInt)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if !exists {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("video")

	if err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	defer file.Close()

	title := r.FormValue("title")

	description := r.FormValue("description")

	video, err := service.UploadsVideo(file, title, description, header.Filename, channelIDInt)

	if err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	if err := writeJSON(video, w); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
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

func HandelGetFile(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "video_id")

	videoIDInt, err := strconv.Atoi(videoID)

	if err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	videoPath, err := service.GetPathVideo(videoIDInt)

	if err != nil {
		http.Error(w, "Internal Servr Error", http.StatusInternalServerError)
		return
	}

	http.ServeFile(w, r, videoPath)
}

func writeJSON(v any, w http.ResponseWriter) error {
	return json.NewEncoder(w).Encode(v)
}
