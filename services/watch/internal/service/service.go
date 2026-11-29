package service

import (
	"github.com/st4pasha/YouTube-Clone/services/watch/internal/models"
	"github.com/st4pasha/YouTube-Clone/services/watch/internal/repositories"
)

func GetVideos() ([]models.Video, error) {
	videos, err := repositories.GetVideos()
	if err != nil {
		return []models.Video{}, err
	}

	return videos, nil
}