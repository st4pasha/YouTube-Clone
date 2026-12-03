package service

import (
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/models"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/repositories"
	videoModels "github.com/st4pasha/YouTube-Clone/services/studio/internal/video/models"
)

func CreateChannel(channelName string) (models.Channel, error) {
	createdChannel, err := repositories.CreateChannel(channelName)
	if err != nil {
		return models.Channel{}, err
	}
	return createdChannel, nil
}

func SubscribeOnChannel(channelID int) error {
	if err := repositories.SubscribeOnChannel(channelID); err != nil {
		return err
	}

	return nil
}

func DeleteChannel(channelID int) error {
	if err := repositories.DeleteChannel(channelID); err != nil {
		return err
	}

	return nil
}

func GetVideosChannel(channelID int) ([]videoModels.Video, error) {
	videos, err := repositories.GetVideosChannel(channelID)

	if err != nil {
		return []videoModels.Video{}, err
	}

	return videos, nil
}

func ExistsChannel(channelID int) (bool, error) {
	exists, err := repositories.ExistsChannel(channelID)

	if err != nil {
		return false, err
	}

	return exists, nil
}
