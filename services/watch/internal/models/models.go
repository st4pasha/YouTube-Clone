package models

type Video struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Views       int    `json:"views"`
	Likes       int    `json:"likes"`
	VideoURL    string `json:"videoURL"`
}
