package service

import (
	"fmt"
	"strings"

	"polymove/polytech/models"
	"polymove/polytech/repository"
)

type NotificationService struct {
	notificationRepo *repository.NotificationRepository
	studentRepo      *repository.StudentRepository
}

func NewNotificationService(notificationRepo *repository.NotificationRepository, studentRepo *repository.StudentRepository) *NotificationService {
	return &NotificationService{notificationRepo: notificationRepo, studentRepo: studentRepo}
}

func (s *NotificationService) HandleOfferCreated(event models.OfferCreatedEvent) error {
	if strings.TrimSpace(event.OfferID) == "" {
		return ErrOfferIDRequired
	}
	if strings.TrimSpace(event.Domain) == "" {
		return ErrDomainRequired
	}

	students, err := s.studentRepo.GetByDomain(event.Domain)
	if err != nil {
		return err
	}

	for _, student := range students {
		notification := &models.Notification{
			StudentID: student.ID,
			Type:      "new_offer",
			OfferID:   event.OfferID,
			Message:   fmt.Sprintf("New %s offer available in %s: %s", event.Domain, event.City, event.Title),
			Read:      false,
		}
		if err := s.notificationRepo.Create(notification); err != nil {
			return err
		}
	}

	return nil
}

func (s *NotificationService) GetStudentNotifications(studentID int64) ([]*models.Notification, error) {
	if studentID <= 0 {
		return nil, ErrStudentIDInvalid
	}
	if _, err := s.studentRepo.GetByID(studentID); err != nil {
		return nil, err
	}
	return s.notificationRepo.GetByStudentID(studentID)
}

func (s *NotificationService) MarkAsRead(notificationID int64) error {
	if notificationID <= 0 {
		return ErrNotificationIDInvalid
	}
	return s.notificationRepo.MarkAsRead(notificationID)
}
