package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"polymove/mi8/models"

	"github.com/redis/go-redis/v9"
)

const (
	keyCityScore    = "city_score:%s"
	keyCityRanking  = "city_scores:ranking"
	baseScore       = 1000
)

// tagImpact holds the score changes for a given tag.
type tagImpact struct {
	safety        int
	economy       int
	qualityOfLife int
	culture       int
}

// tagImpacts maps known tags to their score impacts.
var tagImpacts = map[string]tagImpact{
	"innovation":    {safety: 20, economy: 60, qualityOfLife: 30, culture: 5},
	"culture":       {safety: 0, economy: 15, qualityOfLife: 40, culture: 75},
	"healthcare":    {safety: 30, economy: 20, qualityOfLife: 30, culture: 0},
	"entertainment": {safety: 0, economy: 20, qualityOfLife: 25, culture: 35},
	"crisis":        {safety: -80, economy: -100, qualityOfLife: -60, culture: -30},
	"crime":         {safety: -120, economy: -50, qualityOfLife: -80, culture: -40},
	"disaster":      {safety: -100, economy: -70, qualityOfLife: -90, culture: -30},
}

// CityScoreRepository defines the interface for city score persistence.
type CityScoreRepository interface {
	GetCityScore(city string) (*models.CityScore, error)
	GetTopCities(limit int) ([]models.CityScore, error)
	ApplyNewsImpact(news *models.News) error
}

// RedisCityScoreRepository implements CityScoreRepository using Redis.
//
// Data model:
//   - city_score:{city}   Hash with fields: city, country, safety, economy, quality_of_life, culture, last_updated
//   - city_scores:ranking Sorted Set scored by total score (safety+economy+quality_of_life+culture), member = city
type RedisCityScoreRepository struct {
	client *redis.Client
}

func NewRedisCityScoreRepository(client *redis.Client) *RedisCityScoreRepository {
	return &RedisCityScoreRepository{client: client}
}

func clamp(val int) int {
	if val < 0 {
		return 0
	}
	return val
}

// initCityIfAbsent initialises a city's score to base values if it doesn't exist.
func (r *RedisCityScoreRepository) initCityIfAbsent(ctx context.Context, city, country string) error {
	key := fmt.Sprintf(keyCityScore, city)

	exists, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return err
	}
	if exists > 0 {
		return nil
	}

	pipe := r.client.Pipeline()
	pipe.HSet(ctx, key, map[string]interface{}{
		"city":            city,
		"country":         country,
		"safety":          baseScore,
		"economy":         baseScore,
		"quality_of_life": baseScore,
		"culture":         baseScore,
		"last_updated":    time.Now().Format("2006-01-02"),
	})
	totalScore := float64(baseScore * 4)
	pipe.ZAdd(ctx, keyCityRanking, redis.Z{Score: totalScore, Member: city})
	_, err = pipe.Exec(ctx)
	return err
}

// ApplyNewsImpact updates the city scores based on a news item's tags.
func (r *RedisCityScoreRepository) ApplyNewsImpact(news *models.News) error {
	ctx := context.Background()

	if err := r.initCityIfAbsent(ctx, news.City, news.Country); err != nil {
		return fmt.Errorf("failed to init city %s: %w", news.City, err)
	}

	// Calculate aggregate impact from all tags.
	var delta tagImpact
	for _, tag := range news.Tags {
		if impact, ok := tagImpacts[tag]; ok {
			delta.safety += impact.safety
			delta.economy += impact.economy
			delta.qualityOfLife += impact.qualityOfLife
			delta.culture += impact.culture
		}
	}

	if delta == (tagImpact{}) {
		// No known tags, nothing to update.
		return nil
	}

	key := fmt.Sprintf(keyCityScore, news.City)

	// Read current scores.
	vals, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("failed to read city score for %s: %w", news.City, err)
	}

	safety := parseScore(vals["safety"])
	economy := parseScore(vals["economy"])
	qualityOfLife := parseScore(vals["quality_of_life"])
	culture := parseScore(vals["culture"])

	newSafety := clamp(safety + delta.safety)
	newEconomy := clamp(economy + delta.economy)
	newQualityOfLife := clamp(qualityOfLife + delta.qualityOfLife)
	newCulture := clamp(culture + delta.culture)
	newTotal := float64(newSafety + newEconomy + newQualityOfLife + newCulture)

	pipe := r.client.Pipeline()
	pipe.HSet(ctx, key, map[string]interface{}{
		"safety":          newSafety,
		"economy":         newEconomy,
		"quality_of_life": newQualityOfLife,
		"culture":         newCulture,
		"last_updated":    time.Now().Format("2006-01-02"),
	})
	pipe.ZAdd(ctx, keyCityRanking, redis.Z{Score: newTotal, Member: news.City})
	_, err = pipe.Exec(ctx)
	return err
}

// GetCityScore returns the scores for the given city.
func (r *RedisCityScoreRepository) GetCityScore(city string) (*models.CityScore, error) {
	ctx := context.Background()
	key := fmt.Sprintf(keyCityScore, city)

	vals, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get city score for %s: %w", city, err)
	}
	if len(vals) == 0 {
		return nil, ErrNotFound
	}

	return cityScoreFromMap(vals), nil
}

// GetTopCities returns the top <limit> cities ordered by descending total score.
func (r *RedisCityScoreRepository) GetTopCities(limit int) ([]models.CityScore, error) {
	ctx := context.Background()

	cities, err := r.client.ZRevRange(ctx, keyCityRanking, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get top cities: %w", err)
	}

	result := make([]models.CityScore, 0, len(cities))
	for _, city := range cities {
		key := fmt.Sprintf(keyCityScore, city)
		vals, err := r.client.HGetAll(ctx, key).Result()
		if err != nil || len(vals) == 0 {
			continue
		}
		result = append(result, *cityScoreFromMap(vals))
	}
	return result, nil
}

func cityScoreFromMap(vals map[string]string) *models.CityScore {
	return &models.CityScore{
		City:    vals["city"],
		Country: vals["country"],
		Scores: models.Scores{
			Safety:        parseScore(vals["safety"]),
			Economy:       parseScore(vals["economy"]),
			QualityOfLife: parseScore(vals["quality_of_life"]),
			Culture:       parseScore(vals["culture"]),
		},
		LastUpdated: vals["last_updated"],
	}
}

func parseScore(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return v
}
