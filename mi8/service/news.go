package service

import (
	"fmt"

	"polymove/mi8/models"
	"polymove/mi8/repository"
)

type NewsService struct {
	repo          repository.NewsRepository
	cityScoreRepo repository.CityScoreRepository
	cityStatsRepo repository.CityStatsRepository
}

func NewNewsService(repo repository.NewsRepository, cityScoreRepo repository.CityScoreRepository, cityStatsRepo repository.CityStatsRepository) *NewsService {
	return &NewsService{repo: repo, cityScoreRepo: cityScoreRepo, cityStatsRepo: cityStatsRepo}
}

func (s *NewsService) GetLatestNews(limit int) ([]models.News, error) {
	if limit <= 0 {
		return nil, ErrInvalidLimit
	}
	return s.repo.GetLatestNews(limit)
}

func (s *NewsService) GetLatestNewsByCity(city string, limit int) ([]models.News, error) {
	if city == "" {
		return nil, ErrCityRequired
	}
	if limit <= 0 {
		return nil, ErrInvalidLimit
	}
	return s.repo.GetLatestNewsByCity(city, limit)
}

func (s *NewsService) CreateNews(news *models.News) error {
	if err := validateNews(news); err != nil {
		return err
	}
	if err := s.repo.Create(news); err != nil {
		return err
	}
	if err := s.cityScoreRepo.ApplyNewsImpact(news); err != nil {
		// Non-fatal: log but don't fail the news creation.
		fmt.Printf("warning: failed to apply news impact for city %s: %v\n", news.City, err)
	}
	return nil
}

func (s *NewsService) GetCityScore(city string) (*models.CityScore, error) {
	if city == "" {
		return nil, ErrCityRequired
	}
	return s.cityScoreRepo.GetCityScore(city)
}

func (s *NewsService) GetTopCities(limit int) ([]models.CityScore, error) {
	if limit <= 0 {
		return nil, ErrInvalidLimit
	}
	return s.cityScoreRepo.GetTopCities(limit)
}

func (s *NewsService) ApplyOfferCreated(event *models.OfferCreatedEvent) error {
	if event == nil {
		return ErrOfferEventRequired
	}
	if event.City == "" {
		return ErrCityRequired
	}
	if event.Domain == "" {
		return ErrDomainRequired
	}
	if event.OfferID == "" {
		return ErrIDRequired
	}
	return s.cityStatsRepo.ApplyOfferCreated(event)
}

func (s *NewsService) GetCityStats(city string) (*models.CityStats, error) {
	if city == "" {
		return nil, ErrCityRequired
	}
	return s.cityStatsRepo.GetCityStats(city)
}

func validateNews(news *models.News) error {
	if news.ID == "" {
		return ErrIDRequired
	}
	if news.Name == "" {
		return ErrNameRequired
	}
	if news.Source == "" {
		return ErrSourceRequired
	}
	if news.Date == "" {
		return ErrDateRequired
	}
	if news.City == "" {
		return ErrCityRequired
	}
	if news.Country == "" {
		return ErrCountryRequired
	}
	return nil
}
