package repository

import (
	"database/sql"
	"errors"

	"polymove/polytech/models"
)

type NotificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(notification *models.Notification) error {
	err := r.db.QueryRow(
		`INSERT INTO notifications (student_id, type, offer_id, message, is_read)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (student_id, type, offer_id) DO NOTHING
		 RETURNING id`,
		notification.StudentID,
		notification.Type,
		notification.OfferID,
		notification.Message,
		notification.Read,
	).Scan(&notification.ID)

	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

func (r *NotificationRepository) GetByStudentID(studentID int64) ([]*models.Notification, error) {
	rows, err := r.db.Query(
		`SELECT id, student_id, type, offer_id, message, is_read
		 FROM notifications
		 WHERE student_id = $1
		 ORDER BY id DESC`,
		studentID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notifications := make([]*models.Notification, 0)
	for rows.Next() {
		var item models.Notification
		if err := rows.Scan(&item.ID, &item.StudentID, &item.Type, &item.OfferID, &item.Message, &item.Read); err != nil {
			return nil, err
		}
		notifications = append(notifications, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notifications, nil
}

func (r *NotificationRepository) MarkAsRead(notificationID int64) error {
	res, err := r.db.Exec(`UPDATE notifications SET is_read = TRUE WHERE id = $1`, notificationID)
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
