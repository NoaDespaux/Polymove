package models

type StudentRegisteredEvent struct {
	StudentID int64  `json:"studentId"`
	Name      string `json:"name"`
	Domain    string `json:"domain"`
	CreatedAt string `json:"createdAt"`
}
