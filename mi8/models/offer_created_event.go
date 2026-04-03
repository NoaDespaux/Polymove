package models

type OfferCreatedEvent struct {
	OfferID   string `json:"offerId"`
	Title     string `json:"title"`
	City      string `json:"city"`
	Domain    string `json:"domain"`
	CreatedAt string `json:"createdAt"`
}
