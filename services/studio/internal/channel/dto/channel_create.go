package dto

import "errors"

type ChannelCreateDTO struct {
	ChannelName string `json:"channel_name"`
}

func (c ChannelCreateDTO) Valid() error {
	if c.ChannelName == "" || len(c.ChannelName) < 3 || len(c.ChannelName) > 50 {
		return errors.New("invalid name")
	}

	return nil
}