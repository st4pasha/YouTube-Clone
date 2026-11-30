package serivce

import (
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/models"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/repositories"
)

func CreateVideo(title, descrtiption string) (models.Video, error) {
	video, err := repositories.CreateVideo(title, descrtiption)

	if err != nil {
		return models.Video{}, err
	}

	return video, nil
}
