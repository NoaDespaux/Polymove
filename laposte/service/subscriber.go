package service

import (
	"fmt"
	"log"
	"strings"

	"polymove/laposte/models"
	"polymove/laposte/repository"
)

type SubscriberService struct {
	repo *repository.SubscriberRepository
}

func NewSubscriberService(repo *repository.SubscriberRepository) *SubscriberService {
	return &SubscriberService{repo: repo}
}

func (s *SubscriberService) RegisterStudent(event models.StudentRegisteredEvent) error {
	if event.StudentID <= 0 {
		return ErrStudentIDInvalid
	}
	if strings.TrimSpace(event.Domain) == "" {
		return ErrDomainRequired
	}
	return s.repo.CreateFromRegistration(event)
}

func (s *SubscriberService) GetSubscriber(studentID int64) (*models.Subscriber, error) {
	if studentID <= 0 {
		return nil, ErrStudentIDInvalid
	}
	return s.repo.GetByStudentID(studentID)
}

func (s *SubscriberService) UpdateSubscriber(studentID int64, update *models.SubscriberUpdate) (*models.Subscriber, error) {
	if studentID <= 0 {
		return nil, ErrStudentIDInvalid
	}
	if update.Domain != nil && strings.TrimSpace(*update.Domain) == "" {
		return nil, ErrDomainRequired
	}
	if update.Contact != nil && strings.TrimSpace(*update.Contact) == "" {
		return nil, ErrContactRequired
	}
	if update.Channel != nil {
		if *update.Channel != models.ChannelEmail && *update.Channel != models.ChannelDiscord {
			return nil, ErrInvalidChannel
		}
	}

	return s.repo.UpdateByStudentID(studentID, update)
}

func (s *SubscriberService) DeleteSubscriber(studentID int64) error {
	if studentID <= 0 {
		return ErrStudentIDInvalid
	}
	return s.repo.DeleteByStudentID(studentID)
}

func (s *SubscriberService) SendOfferAlerts(event models.OfferCreatedEvent) error {
	if strings.TrimSpace(event.OfferID) == "" {
		return ErrOfferIDRequired
	}
	if strings.TrimSpace(event.Domain) == "" {
		return ErrDomainRequired
	}

	subscribers, err := s.repo.GetEnabledByDomain(event.Domain)
	if err != nil {
		return err
	}

	for _, subscriber := range subscribers {
		if strings.TrimSpace(subscriber.Contact) == "" {
			continue
		}
		message := fmt.Sprintf("[offer alert] studentId=%d channel=%s contact=%s offerId=%s city=%s title=%s",
			subscriber.StudentID,
			subscriber.Channel,
			subscriber.Contact,
			event.OfferID,
			event.City,
			event.Title,
		)
		log.Print(message)
	}

	return nil
}
