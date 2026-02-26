package models

type Scores struct {
	QualityOfLife int `json:"quality_of_life"`
	Safety        int `json:"safety"`
	Economy       int `json:"economy"`
	Culture       int `json:"culture"`
}

type CityScore struct {
	City        string `json:"city"`
	Country     string `json:"country"`
	Scores      Scores `json:"scores"`
	LastUpdated string `json:"last_updated"`
}
