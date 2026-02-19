package models

type Student struct {
	ID        int64  `json:"id"`
	Firstname string `json:"firstname"`
	Name      string `json:"name"`
	Domain    string `json:"domain"`
}

type StudentUpdate struct {
	Firstname *string `json:"firstname"`
	Name      *string `json:"name"`
	Domain    *string `json:"domain"`
}
