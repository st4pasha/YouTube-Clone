package service

import (
	"mime/multipart"

	"github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/service"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/models"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/repositories"
)

func UploadsVideo(file multipart.File, title, description, fileName string, channelID int) (models.Video, error) {

	video := models.Video{ID: 0, Title: title, Description: description}

	if err := video.Valid(); err != nil {
		return models.Video{}, err
	}

	video, err := repositories.UploadsVideo(file, fileName, channelID, video)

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

func GetPathVideo(videoID int) (string, error) {
	pathVideo, err := repositories.GetPathVideo(videoID)

	if err != nil {
		return "", err
	}
	
	return pathVideo, nil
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
