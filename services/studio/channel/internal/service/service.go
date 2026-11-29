package service

import (
	"github.com/st4pasha/YouTube-Clone/services/studio/channel/internal/models"
	"github.com/st4pasha/YouTube-Clone/services/studio/channel/internal/repositories"
)

func CreateChannel(channelName string) (models.Channel, error) {
	createdChannel, err := repositories.CreateChannel(channelName)
	if err != nil {
		return models.Channel{}, nil	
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