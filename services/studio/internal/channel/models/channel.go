package models

type Channel struct {
    ID          int    `json:"id"`
    ChannelName string `json:"channel_name"`
    Followers   int    `json:"followers"`
}