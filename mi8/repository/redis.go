package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"polymove/mi8/models"

	"github.com/redis/go-redis/v9"
)

const (
	keyAllNews  = "news:all"
	keyNewsHash = "news:%s"
	keyCityNews = "news:city:%s"
)

// RedisNewsRepository implements NewsRepository using Redis.
//
// Data model:
//   - news:{id}          Redis Hash holding all fields of a News item
//   - news:all           Sorted Set scored by Unix timestamp (ascending), member = id
//   - news:city:{city}   Sorted Set scored by Unix timestamp (ascending), member = id
type RedisNewsRepository struct {
	client *redis.Client
}

func NewRedisNewsRepository(client *redis.Client) *RedisNewsRepository {
	return &RedisNewsRepository{client: client}
}

func (r *RedisNewsRepository) Create(news *models.News) error {
	ctx := context.Background()

	t, err := time.Parse("2006-01-02", news.Date)
	if err != nil {
		t = time.Now()
	}
	score := float64(t.Unix())

	tagsJSON, err := json.Marshal(news.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	hashKey := fmt.Sprintf(keyNewsHash, news.ID)
	cityKey := fmt.Sprintf(keyCityNews, news.City)

	pipe := r.client.Pipeline()

	pipe.HSet(ctx, hashKey, map[string]interface{}{
		"id":      news.ID,
		"name":    news.Name,
		"source":  news.Source,
		"date":    news.Date,
		"tags":    string(tagsJSON),
		"city":    news.City,
		"country": news.Country,
	})

	pipe.ZAdd(ctx, keyAllNews, redis.Z{Score: score, Member: news.ID})

	pipe.ZAdd(ctx, cityKey, redis.Z{Score: score, Member: news.ID})

	_, err = pipe.Exec(ctx)
	return err
}

func (r *RedisNewsRepository) GetLatestNews(limit int) ([]models.News, error) {
	ctx := context.Background()

	ids, err := r.client.ZRevRange(ctx, keyAllNews, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get latest news ids: %w", err)
	}

	return r.fetchNewsByIDs(ctx, ids)
}

func (r *RedisNewsRepository) GetLatestNewsByCity(city string, limit int) ([]models.News, error) {
	ctx := context.Background()

	cityKey := fmt.Sprintf(keyCityNews, city)
	ids, err := r.client.ZRevRange(ctx, cityKey, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get news ids for city %s: %w", city, err)
	}

	return r.fetchNewsByIDs(ctx, ids)
}

func (r *RedisNewsRepository) GetAll() ([]models.News, error) {
	ctx := context.Background()

	ids, err := r.client.ZRevRange(ctx, keyAllNews, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get all news ids: %w", err)
	}

	return r.fetchNewsByIDs(ctx, ids)
}

func (r *RedisNewsRepository) fetchNewsByIDs(ctx context.Context, ids []string) ([]models.News, error) {
	if len(ids) == 0 {
		return []models.News{}, nil
	}

	pipe := r.client.Pipeline()
	cmds := make([]*redis.MapStringStringCmd, len(ids))
	for i, id := range ids {
		cmds[i] = pipe.HGetAll(ctx, fmt.Sprintf(keyNewsHash, id))
	}
	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return nil, fmt.Errorf("failed to fetch news: %w", err)
	}

	news := make([]models.News, 0, len(ids))
	for _, cmd := range cmds {
		fields := cmd.Val()
		if len(fields) == 0 {
			continue
		}

		var tags []string
		if raw, ok := fields["tags"]; ok {
			_ = json.Unmarshal([]byte(raw), &tags)
		}

		news = append(news, models.News{
			ID:      fields["id"],
			Name:    fields["name"],
			Source:  fields["source"],
			Date:    fields["date"],
			Tags:    tags,
			City:    fields["city"],
			Country: fields["country"],
		})
	}

	return news, nil
}
