package service

import (
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/service"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/models"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/repositories"
)

func CreateVideo(title, descrtiption string, channelID int) (models.Video, error) {

	video := models.Video{Title: title, Description: descrtiption, ID: 0}

	if err := video.Valid(); err != nil {
		return models.Video{}, err
	}

	video, err := repositories.CreateVideo(video, channelID)

	if err != nil {
		return models.Video{}, err
	}

	return video, nil
}

func CheckExistsChannel(channelID int) (bool, error) {
	exists, err := service.ExistsChannel(channelID)

	if err != nil {
		return false, err
	}

	return exists, nil
}

func GetVideosChannel(channelID int) ([]models.Video, error) {
	videos, err := repositories.GetVideosChannel(channelID)

	if err != nil {
		return []models.Video{}, err
	}

	return videos, nil
}

func LikeVideo(videoID int) error {
	if err := repositories.LikeVideo(videoID); err != nil {
		return err
	}

	return nil
}

func GetVideo(videoID int) (models.Video, error) {
	video, err := repositories.GetVideo(videoID)

	if err != nil {
		return models.Video{}, err
	}

	return video, nil
}

func GetVideos() ([]models.Video, error) {
	videos, err := repositories.GetVideos()

	if err != nil {
		return []models.Video{}, err
	}

	return videos, nil
}

func DeleteVideo(videoID int) error {
	if err := repositories.DeleteVideo(videoID); err != nil {
		return err
	}

	return nil
}
