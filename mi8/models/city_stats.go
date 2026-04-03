package models

type CityStats struct {
	City           string         `json:"city"`
	TotalOffers    int            `json:"totalOffers"`
	OffersByDomain map[string]int `json:"offersByDomain"`
	LastOfferDate  string         `json:"lastOfferDate"`
}
