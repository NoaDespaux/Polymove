package models

type Notification struct {
	ID        int64  `json:"id"`
	StudentID int64  `json:"studentId"`
	Type      string `json:"type"`
	OfferID   string `json:"offerId"`
	Message   string `json:"message"`
	Read      bool   `json:"read"`
}
