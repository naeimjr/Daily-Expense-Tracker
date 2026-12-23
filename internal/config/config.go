package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

type Config struct {
	Addr      string
	DBPath    string
	JWTSecret string
	Location  *time.Location
}

func Load() (Config, error) {
	addr := envOr("ADDR", "127.0.0.1:8080")
	dbPath := envOr("DB_PATH", "./data/expenses.db")
	jwtSecret := os.Getenv("JWT_SECRET")
	if len([]byte(jwtSecret)) < 32 {
		return Config{}, errors.New("JWT_SECRET must be set to at least 32 bytes")
	}

	timezone := envOr("APP_TIMEZONE", "Asia/Dhaka")
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return Config{}, fmt.Errorf("load APP_TIMEZONE: %w", err)
	}

	return Config{
		Addr:      addr,
		DBPath:    dbPath,
		JWTSecret: jwtSecret,
		Location:  location,
	}, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
