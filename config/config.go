package config

import (
	"backend/pkg/database"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Database database.Config
}

func getEnvInt( key string, fallback int ) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil { return fallback }
	return value
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		Database: database.Config{
			Host:     os.Getenv("DB_HOST"),
			Port:     uint16(getEnvInt("DB_PORT", 5432)),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Name:     os.Getenv("DB_NAME"),
			SSLMode:  os.Getenv("DB_SSLMODE"),
			MaxConns: int32(getEnvInt("DB_MAX_CONNS", 20)),
			MinConns: int32(getEnvInt("DB_MIN_CONNS", 2)),
		},
	}
}


ох