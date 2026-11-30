package dto

import "errors"

type CreateVideoDTO struct {
	Title string `json:"title"`
	Description string `json:"description"`
}

func (video CreateVideoDTO) Valid() error {
	if video.Title == "" || len(video.Title) < 3 || len(video.Title) > 100 {
		return errors.New("invalid title")
	}

	return nil
}