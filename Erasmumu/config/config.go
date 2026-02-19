package config

import (
	"os"
	"time"
)

type MongoConfig struct {
	URI        string
	Database   string
	Collection string
}

func LoadMongoConfig() MongoConfig {
	return MongoConfig{
		URI:        EnvOr("MONGO_URI", "mongodb://erasmumu-db:27017"),
		Database:   EnvOr("MONGO_DB", "erasmumu"),
		Collection: EnvOr("MONGO_COLLECTION", "offers"),
	}
}

type ServerConfig struct {
	Port string
}

func LoadServerConfig() ServerConfig {
	return ServerConfig{
		Port: EnvOr("PORT", "8085"),
	}
}

func EnvOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

const MongoConnectTimeout = 20 * time.Second
const MongoPingTimeout = 2 * time.Second
