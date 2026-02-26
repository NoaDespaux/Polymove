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

func EnvOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
