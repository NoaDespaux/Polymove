package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"polymove/polytech/models"
)

type StudentRepository struct {
	db *sql.DB
}

func NewStudentRepository(db *sql.DB) *StudentRepository {
	return &StudentRepository{db: db}
}

func (r *StudentRepository) Create(s *models.Student) error {
	err := r.db.QueryRow(
		`INSERT INTO students (firstname, name, domain) VALUES ($1, $2, $3) RETURNING id`,
		s.Firstname, s.Name, s.Domain,
	).Scan(&s.ID)
	return err
}

func (r *StudentRepository) GetByID(id int64) (*models.Student, error) {
	var s models.Student
	err := r.db.QueryRow(
		`SELECT id, firstname, name, domain FROM students WHERE id = $1`,
		id,
	).Scan(&s.ID, &s.Firstname, &s.Name, &s.Domain)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (r *StudentRepository) GetByDomain(domain string) ([]*models.Student, error) {
	rows, err := r.db.Query(
		`SELECT id, firstname, name, domain FROM students WHERE domain = $1 ORDER BY id`,
		domain,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	students := make([]*models.Student, 0)
	for rows.Next() {
		var s models.Student
		if err := rows.Scan(&s.ID, &s.Firstname, &s.Name, &s.Domain); err != nil {
			return nil, err
		}
		students = append(students, &s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return students, nil
}

func (r *StudentRepository) Update(id int64, update *models.StudentUpdate) (*models.Student, error) {
	setClauses := make([]string, 0)
	args := make([]any, 0)
	argPos := 1

	if update.Firstname != nil {
		setClauses = append(setClauses, fmt.Sprintf("firstname = $%d", argPos))
		args = append(args, strings.TrimSpace(*update.Firstname))
		argPos++
	}
	if update.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argPos))
		args = append(args, strings.TrimSpace(*update.Name))
		argPos++
	}
	if update.Domain != nil {
		setClauses = append(setClauses, fmt.Sprintf("domain = $%d", argPos))
		args = append(args, strings.TrimSpace(*update.Domain))
		argPos++
	}

	if len(setClauses) == 0 {
		return nil, ErrNoFieldsToUpdate
	}

	args = append(args, id)
	query := fmt.Sprintf(
		`UPDATE students SET %s WHERE id = $%d`,
		strings.Join(setClauses, ", "),
		argPos,
	)

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return nil, err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, ErrNotFound
	}

	return r.GetByID(id)
}

func (r *StudentRepository) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM students WHERE id = $1`, id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}
