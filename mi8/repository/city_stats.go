package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"polymove/mi8/models"
)

const keyCityOfferStats = "city_offer_stats:%s"

type CityStatsRepository interface {
	ApplyOfferCreated(event *models.OfferCreatedEvent) error
	GetCityStats(city string) (*models.CityStats, error)
}

type RedisCityStatsRepository struct {
	client *redis.Client
}

func NewRedisCityStatsRepository(client *redis.Client) *RedisCityStatsRepository {
	return &RedisCityStatsRepository{client: client}
}

func (r *RedisCityStatsRepository) ApplyOfferCreated(event *models.OfferCreatedEvent) error {
	ctx := context.Background()
	key := fmt.Sprintf(keyCityOfferStats, event.City)

	stats, err := r.GetCityStats(event.City)
	if err != nil {
		if err != ErrNotFound {
			return err
		}
		stats = &models.CityStats{City: event.City, OffersByDomain: map[string]int{}}
	}

	domain := strings.TrimSpace(event.Domain)
	stats.TotalOffers++
	stats.OffersByDomain[domain] = stats.OffersByDomain[domain] + 1

	if event.CreatedAt != "" {
		stats.LastOfferDate = event.CreatedAt
	} else {
		stats.LastOfferDate = time.Now().UTC().Format(time.RFC3339)
	}

	byDomainJSON, err := json.Marshal(stats.OffersByDomain)
	if err != nil {
		return fmt.Errorf("marshal offersByDomain: %w", err)
	}

	_, err = r.client.HSet(ctx, key, map[string]interface{}{
		"city":             stats.City,
		"total_offers":     stats.TotalOffers,
		"offers_by_domain": string(byDomainJSON),
		"last_offer_date":  stats.LastOfferDate,
	}).Result()
	return err
}

func (r *RedisCityStatsRepository) GetCityStats(city string) (*models.CityStats, error) {
	ctx := context.Background()
	key := fmt.Sprintf(keyCityOfferStats, city)

	vals, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("get city stats for %s: %w", city, err)
	}
	if len(vals) == 0 {
		return nil, ErrNotFound
	}

	stats := &models.CityStats{
		City:           vals["city"],
		TotalOffers:    parseScore(vals["total_offers"]),
		OffersByDomain: map[string]int{},
		LastOfferDate:  vals["last_offer_date"],
	}

	if raw := vals["offers_by_domain"]; raw != "" {
		_ = json.Unmarshal([]byte(raw), &stats.OffersByDomain)
	}

	return stats, nil
}
