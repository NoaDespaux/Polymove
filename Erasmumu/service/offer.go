package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"polymove/erasmumu/models"
	"polymove/erasmumu/repository"
)

type OfferService struct {
	repo      *repository.OfferRepository
	publisher OfferCreatedPublisher
}

type OfferCreatedPublisher interface {
	PublishOfferCreated(event models.OfferCreatedEvent) error
}

func NewOfferService(repo *repository.OfferRepository, publisher OfferCreatedPublisher) *OfferService {
	return &OfferService{repo: repo, publisher: publisher}
}

func (s *OfferService) CreateOffer(ctx context.Context, offer *models.Offer) error {
	if err := validateOffer(offer); err != nil {
		return err
	}
	if !offer.Available {
		offer.Available = true
	}
	if err := s.repo.Create(ctx, offer); err != nil {
		return err
	}

	if s.publisher != nil {
		event := models.OfferCreatedEvent{
			OfferID:   offer.ID,
			Title:     offer.Title,
			City:      offer.City,
			Domain:    offer.Domain,
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		if err := s.publisher.PublishOfferCreated(event); err != nil {
			return fmt.Errorf("offer created but event publish failed: %w", err)
		}
	}

	return nil
}

func (s *OfferService) GetOfferByID(ctx context.Context, id string) (*models.Offer, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *OfferService) GetOffersByDomain(ctx context.Context, domain string) ([]*models.Offer, error) {
	if strings.TrimSpace(domain) == "" {
		return nil, ErrDomainRequired
	}
	return s.repo.GetByDomain(ctx, domain)
}

func (s *OfferService) GetOffersByCity(ctx context.Context, city string) ([]*models.Offer, error) {
	if strings.TrimSpace(city) == "" {
		return nil, ErrCityRequired
	}
	return s.repo.GetByCity(ctx, city)
}

func (s *OfferService) UpdateOffer(ctx context.Context, id string, update *models.OfferUpdate) (*models.Offer, error) {
	return s.repo.Update(ctx, id, update)
}

func (s *OfferService) DeleteOffer(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func validateOffer(offer *models.Offer) error {
	if strings.TrimSpace(offer.Title) == "" {
		return ErrTitleRequired
	}
	if strings.TrimSpace(offer.Link) == "" {
		return ErrLinkRequired
	}
	if strings.TrimSpace(offer.City) == "" {
		return ErrCityRequired
	}
	if strings.TrimSpace(offer.Domain) == "" {
		return ErrDomainRequired
	}
	if strings.TrimSpace(offer.StartDate) == "" {
		return ErrStartDateRequired
	}
	if strings.TrimSpace(offer.EndDate) == "" {
		return ErrEndDateRequired
	}
	if offer.Salary < 0 {
		return ErrSalaryInvalid
	}
	return nil
}

func DefaultContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}
