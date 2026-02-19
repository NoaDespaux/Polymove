package models

type Offer struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Link      string  `json:"link"`
	City      string  `json:"city"`
	Domain    string  `json:"domain"`
	Salary    float64 `json:"salary"`
	StartDate string  `json:"startDate"`
	EndDate   string  `json:"endDate"`
	Available bool    `json:"available"`
}

type OfferUpdate struct {
	Title     *string  `json:"title"`
	Link      *string  `json:"link"`
	City      *string  `json:"city"`
	Domain    *string  `json:"domain"`
	Salary    *float64 `json:"salary"`
	StartDate *string  `json:"startDate"`
	EndDate   *string  `json:"endDate"`
	Available *bool    `json:"available"`
}
