package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"polymove/laposte/models"
)

type SubscriberRepository struct {
	db *sql.DB
}

func NewSubscriberRepository(db *sql.DB) *SubscriberRepository {
	return &SubscriberRepository{db: db}
}

func (r *SubscriberRepository) CreateFromRegistration(event models.StudentRegisteredEvent) error {
	_, err := r.db.Exec(
		`INSERT INTO subscribers (student_id, domain, channel, contact, enabled)
		 VALUES ($1, $2, 'email', '', FALSE)
		 ON CONFLICT (student_id) DO UPDATE SET domain = EXCLUDED.domain, updated_at = CURRENT_TIMESTAMP`,
		event.StudentID,
		event.Domain,
	)
	return err
}

func (r *SubscriberRepository) GetByStudentID(studentID int64) (*models.Subscriber, error) {
	var subscriber models.Subscriber
	var channel string
	err := r.db.QueryRow(
		`SELECT student_id, domain, channel, contact, enabled
		 FROM subscribers
		 WHERE student_id = $1`,
		studentID,
	).Scan(
		&subscriber.StudentID,
		&subscriber.Domain,
		&channel,
		&subscriber.Contact,
		&subscriber.Enabled,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	subscriber.Channel = models.Channel(channel)
	return &subscriber, nil
}

func (r *SubscriberRepository) UpdateByStudentID(studentID int64, update *models.SubscriberUpdate) (*models.Subscriber, error) {
	setClauses := make([]string, 0)
	args := make([]any, 0)
	argPos := 1

	if update.Domain != nil {
		setClauses = append(setClauses, fmt.Sprintf("domain = $%d", argPos))
		args = append(args, strings.TrimSpace(*update.Domain))
		argPos++
	}
	if update.Channel != nil {
		setClauses = append(setClauses, fmt.Sprintf("channel = $%d", argPos))
		args = append(args, string(*update.Channel))
		argPos++
	}
	if update.Contact != nil {
		setClauses = append(setClauses, fmt.Sprintf("contact = $%d", argPos))
		args = append(args, strings.TrimSpace(*update.Contact))
		argPos++
	}
	if update.Enabled != nil {
		setClauses = append(setClauses, fmt.Sprintf("enabled = $%d", argPos))
		args = append(args, *update.Enabled)
		argPos++
	}

	if len(setClauses) == 0 {
		return nil, ErrNoFieldsToUpdate
	}

	setClauses = append(setClauses, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, studentID)

	query := fmt.Sprintf(
		`UPDATE subscribers SET %s WHERE student_id = $%d`,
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

	return r.GetByStudentID(studentID)
}

func (r *SubscriberRepository) DeleteByStudentID(studentID int64) error {
	res, err := r.db.Exec(`DELETE FROM subscribers WHERE student_id = $1`, studentID)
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

func (r *SubscriberRepository) GetEnabledByDomain(domain string) ([]*models.Subscriber, error) {
	rows, err := r.db.Query(
		`SELECT student_id, domain, channel, contact, enabled
		 FROM subscribers
		 WHERE domain = $1 AND enabled = TRUE
		 ORDER BY student_id`,
		domain,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subscribers := make([]*models.Subscriber, 0)
	for rows.Next() {
		var subscriber models.Subscriber
		var channel string
		if err := rows.Scan(
			&subscriber.StudentID,
			&subscriber.Domain,
			&channel,
			&subscriber.Contact,
			&subscriber.Enabled,
		); err != nil {
			return nil, err
		}
		subscriber.Channel = models.Channel(channel)
		subscribers = append(subscribers, &subscriber)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subscribers, nil
}
