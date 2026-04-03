package config

import (
	"fmt"
	"os"
	"time"
)

type ServerConfig struct {
	Port string
}

func LoadServerConfig() ServerConfig {
	return ServerConfig{Port: EnvOr("PORT", "8086")}
}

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
		User:     EnvOr("DB_USER", "postgres"),
		Password: EnvOr("DB_PASSWORD", "postgres"),
		Name:     EnvOr("DB_NAME", "laposte"),
		SSLMode:  EnvOr("DB_SSLMODE", "disable"),
	}
}

type RabbitMQConfig struct {
	URL               string
	Exchange          string
	StudentRoutingKey string
	StudentQueue      string
	OfferRoutingKey   string
	OfferQueue        string
}

func LoadRabbitMQConfig() RabbitMQConfig {
	return RabbitMQConfig{
		URL:               EnvOr("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		Exchange:          EnvOr("EVENTS_EXCHANGE", "polymove.events"),
		StudentRoutingKey: EnvOr("STUDENT_ROUTING_KEY", "student.registered"),
		StudentQueue:      EnvOr("STUDENT_QUEUE", "laposte.student.registered"),
		OfferRoutingKey:   EnvOr("OFFER_ROUTING_KEY", "offer.created"),
		OfferQueue:        EnvOr("OFFER_QUEUE", "laposte.offer.created"),
	}
}

func EnvOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

const DBWaitTimeout = 20 * time.Second
const DBWaitInterval = 500 * time.Millisecond
