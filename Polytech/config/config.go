package config

import (
	"fmt"
	"os"
	"time"
)

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func (c DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host,
		c.Port,
		c.User,
		c.Password,
		c.Name,
		c.SSLMode,
	)
}

func LoadDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Host:     EnvOr("DB_HOST", "localhost"),
		Port:     EnvOr("DB_PORT", "5432"),
		User:     EnvOr("DB_USER", "polytech"),
		Password: EnvOr("DB_PASSWORD", "polytech"),
		Name:     EnvOr("DB_NAME", "polytech"),
		SSLMode:  EnvOr("DB_SSLMODE", "disable"),
	}
}

type ServerConfig struct {
	Port string
}

func LoadServerConfig() ServerConfig {
	return ServerConfig{
		Port: EnvOr("PORT", "8084"),
	}
}

func EnvOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

const DBWaitTimeout = 20 * time.Second

const DBWaitInterval = 500 * time.Millisecond
