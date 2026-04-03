package models

type Channel string

const (
	ChannelEmail   Channel = "email"
	ChannelDiscord Channel = "discord"
)

type Subscriber struct {
	StudentID int64   `json:"studentId"`
	Domain    string  `json:"domain"`
	Channel   Channel `json:"channel"`
	Contact   string  `json:"contact"`
	Enabled   bool    `json:"enabled"`
}

type SubscriberUpdate struct {
	Domain  *string  `json:"domain"`
	Channel *Channel `json:"channel"`
	Contact *string  `json:"contact"`
	Enabled *bool    `json:"enabled"`
}
