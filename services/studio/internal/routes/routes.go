package routes

import (
	"github.com/go-chi/chi/v5"
	channel "github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/handler"
	video "github.com/st4pasha/YouTube-Clone/services/studio/internal/video/handler"
)

func RegisterRoutes(r *chi.Mux) {

	// channel routes
	r.Post("/channels", channel.HandleCreateChannel)
	r.Post("/channels/subscribe/{channel_id}", channel.HandleSubscribeChannel)
	r.Delete("/channels/{channel_id}", channel.HandleDeleteChannel)
	r.Get("/channels/{channel_id}/videos", channel.HandleGetVideosChannel)

	// video routes
	r.Post("/videos/{channel_id}", video.HandleCreateVideo)
	r.Post("/videos/like/{video_id}", video.HandleLikeVideo)
	r.Get("/videos/{video_id}", video.HandleGetVideo)
	r.Get("/videos", video.HandleGetVideos)
	r.Delete("/videos/{video_id}", video.HandelDeleteVideo)
}
