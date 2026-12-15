package models

import "errors"

type Video struct {
	ID          int
	Title       string
	Description string
	Views       int
	Likes       int
	VideoURL string
}

func (v Video) Valid() error {
	if v.Title == "" || len(v.Title) < 3 || len(v.Title) > 100 {
		return errors.New("invalid title")
	}

	return nil
}
