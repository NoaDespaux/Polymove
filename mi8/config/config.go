package config

import "os"

type GRPCConfig struct {
	Port string
}

func LoadGRPCConfig() GRPCConfig {
	return GRPCConfig{
		Port: EnvOr("GRPC_PORT", "50051"),
	}
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

func LoadRedisConfig() RedisConfig {
	return RedisConfig{
		Host:     EnvOr("REDIS_HOST", "mi8-redis"),
		Port:     EnvOr("REDIS_PORT", "6379"),
		Password: EnvOr("REDIS_PASSWORD", ""),
		DB:       0,
	}
}

type RabbitMQConfig struct {
	URL             string
	Exchange        string
	NewsRoutingKey  string
	NewsQueue       string
	OfferRoutingKey string
	OfferQueue      string
}

func LoadRabbitMQConfig() RabbitMQConfig {
	return RabbitMQConfig{
		URL:             EnvOr("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		Exchange:        EnvOr("EVENTS_EXCHANGE", "polymove.events"),
		NewsRoutingKey:  EnvOr("NEWS_ROUTING_KEY", "news.created"),
		NewsQueue:       EnvOr("NEWS_QUEUE", "mi8.news.created"),
		OfferRoutingKey: EnvOr("OFFER_ROUTING_KEY", "offer.created"),
		OfferQueue:      EnvOr("OFFER_QUEUE", "mi8.offer.created"),
	}
}

func EnvOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
