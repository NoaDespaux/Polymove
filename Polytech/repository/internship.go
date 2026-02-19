package repository

import (
	"database/sql"
	"errors"

	"polymove/polytech/models"
)

type InternshipRepository struct {
	db *sql.DB
}

func NewInternshipRepository(db *sql.DB) *InternshipRepository {
	return &InternshipRepository{db: db}
}

func (r *InternshipRepository) Create(internship *models.Internship) error {
	err := r.db.QueryRow(
		`INSERT INTO internships (student_id, offer_id, status, message) 
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		internship.StudentID, internship.OfferID, internship.Status, internship.Message,
	).Scan(&internship.ID)
	return err
}

func (r *InternshipRepository) GetByID(id int64) (*models.Internship, error) {
	var internship models.Internship
	err := r.db.QueryRow(
		`SELECT id, student_id, offer_id, status, message FROM internships WHERE id = $1`,
		id,
	).Scan(&internship.ID, &internship.StudentID, &internship.OfferID, &internship.Status, &internship.Message)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &internship, nil
}
