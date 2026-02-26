package repository

import (
	"polymove/mi8/models"
	"sort"
	"sync"
)

type NewsRepository interface {
	GetLatestNews(limit int) ([]models.News, error)
	GetLatestNewsByCity(city string, limit int) ([]models.News, error)
	Create(news *models.News) error
	GetAll() ([]models.News, error)
}

type ArrayNewsRepository struct {
	news []models.News
	mu   sync.RWMutex
}

func NewArrayNewsRepository() *ArrayNewsRepository {
	repo := &ArrayNewsRepository{
		news: make([]models.News, 0),
	}

	repo.initTestData()

	return repo
}

func (r *ArrayNewsRepository) initTestData() {
	testNews := []models.News{
		{
			ID:      "1",
			Name:    "Paris Tech Summit 2026 Announced",
			Source:  "Tech News Daily",
			Date:    "2026-02-18",
			Tags:    []string{"technology", "conference", "innovation"},
			City:    "Paris",
			Country: "France",
		},
		{
			ID:      "2",
			Name:    "New Metro Line Opens in Paris",
			Source:  "Paris Transportation",
			Date:    "2026-02-17",
			Tags:    []string{"transportation", "infrastructure"},
			City:    "Paris",
			Country: "France",
		},
		{
			ID:      "3",
			Name:    "Berlin Startup Ecosystem Grows 30%",
			Source:  "European Business Review",
			Date:    "2026-02-16",
			Tags:    []string{"startup", "business", "economy"},
			City:    "Berlin",
			Country: "Germany",
		},
		{
			ID:      "4",
			Name:    "London Art Gallery Unveils New Exhibition",
			Source:  "Arts & Culture Magazine",
			Date:    "2026-02-15",
			Tags:    []string{"art", "culture", "exhibition"},
			City:    "London",
			Country: "UK",
		},
		{
			ID:      "5",
			Name:    "Tokyo Olympics Preparation Update",
			Source:  "Sports International",
			Date:    "2026-02-14",
			Tags:    []string{"sports", "olympics", "international"},
			City:    "Tokyo",
			Country: "Japan",
		},
	}

	r.news = testNews
}

func (r *ArrayNewsRepository) GetLatestNews(limit int) ([]models.News, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	sorted := make([]models.News, len(r.news))
	copy(sorted, r.news)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Date > sorted[j].Date
	})

	if limit > len(sorted) {
		limit = len(sorted)
	}

	return sorted[:limit], nil
}

func (r *ArrayNewsRepository) GetLatestNewsByCity(city string, limit int) ([]models.News, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	filtered := make([]models.News, 0)
	for _, news := range r.news {
		if news.City == city {
			filtered = append(filtered, news)
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Date > filtered[j].Date
	})

	if limit > len(filtered) {
		limit = len(filtered)
	}

	return filtered[:limit], nil
}

func (r *ArrayNewsRepository) Create(news *models.News) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.news = append(r.news, *news)
	return nil
}

func (r *ArrayNewsRepository) GetAll() ([]models.News, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]models.News, len(r.news))
	copy(result, r.news)
	return result, nil
}
