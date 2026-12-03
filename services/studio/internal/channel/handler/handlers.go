package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/dto"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/service"
)

func HandleCreateChannel(w http.ResponseWriter, r *http.Request) {
	var channel dto.ChannelCreateDTO

	if err := json.NewDecoder(r.Body).Decode(&channel); err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	if err := channel.Valid(); err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	createdChannel, err := service.CreateChannel(channel.ChannelName)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(201)

	if err := writeJSON(createdChannel, w); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func HandleSubscribeChannel(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channel_id")

	if channelID == "" {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	channelIDInt, err := strconv.Atoi(channelID)
	if err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	err = service.SubscribeOnChannel(channelIDInt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Status Bad Request", http.StatusBadRequest)
			return
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(201)
}

func HandleDeleteChannel(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channel_id")

	channelIDInt, err := strconv.Atoi(channelID)
	if err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	err = service.DeleteChannel(channelIDInt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Status Bad Request", http.StatusBadRequest)
			return
		}

		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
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

func writeJSON(v any, w http.ResponseWriter) error {
	return json.NewEncoder(w).Encode(v)
}
