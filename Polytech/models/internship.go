package models

type Internship struct {
	ID        int64  `json:"id"`
	StudentID int64  `json:"studentId"`
	OfferID   string `json:"offerId"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

type InternshipRequest struct {
	StudentID int64  `json:"studentId"`
	OfferID   string `json:"offerId"`
}
