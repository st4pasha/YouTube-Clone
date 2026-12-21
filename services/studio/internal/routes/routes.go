package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	channel "github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/handler"
	video "github.com/st4pasha/YouTube-Clone/services/studio/internal/video/handler"
)

func RegisterRoutes(r *chi.Mux) {

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173"},
		AllowedMethods: []string{"GET", "POST", "DELETE"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
	}))

	// channel routes
	r.Post("/app/v1/channels", channel.HandleCreateChannel)
	r.Post("/app/v1/channels/subscribe/{channel_id}", channel.HandleSubscribeChannel)
	r.Delete("/app/v1/channels/{channel_id}", channel.HandleDeleteChannel)

	// video routes
	r.Post("/app/v1/videos/{channel_id}", video.HandleUploadsVideo)
	r.Post("/app/v1/videos/like/{video_id}", video.HandleLikeVideo)
	r.Get("/app/v1/videos/{video_id}", video.HandleGetVideo)
	r.Get("/app/v1/videos", video.HandleGetVideos)
	r.Delete("/app/v1/videos/{video_id}", video.HandelDeleteVideo)
	r.Get("/app/v1/videos/channel/{channel_id}", video.HandleGetVideosChannel)

	// video.mp4 router
	r.Get("/videos/{video_id}", video.HandelGetFile)
}
