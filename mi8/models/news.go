package models

type News struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Source  string   `json:"source"`
	Date    string   `json:"date"`
	Tags    []string `json:"tags"`
	City    string   `json:"city"`
	Country string   `json:"country"`
}
