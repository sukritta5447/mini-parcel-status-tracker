// Package config อ่านค่า config ทั้งหมดจาก environment variables
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	AppPort        string
	DatabaseURL    string
	RedisAddr      string
	ParcelCacheTTL time.Duration
}

// Load คืน error ที่บอกชื่อ env ที่ขาดครบทุกตัว เพื่อให้แอปพังตั้งแต่ตอนเริ่ม ไม่ใช่ตอนมี request
func Load() (Config, error) {
	var missing []string

	getEnv := func(key string) string {
		value := os.Getenv(key)
		if value == "" {
			missing = append(missing, key)
		}
		return value
	}

	cfg := Config{
		AppPort:   getEnv("APP_PORT"),
		RedisAddr: getEnv("REDIS_ADDR"),
	}

	dbHost := getEnv("DB_HOST")
	dbPort := getEnv("DB_PORT")
	dbUser := getEnv("DB_USER")
	dbPassword := getEnv("DB_PASSWORD")
	dbName := getEnv("DB_NAME")
	cacheTTL := getEnv("PARCEL_CACHE_TTL")

	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required env: %s", strings.Join(missing, ", "))
	}

	ttl, err := time.ParseDuration(cacheTTL)
	if err != nil || ttl <= 0 {
		return Config{}, fmt.Errorf("PARCEL_CACHE_TTL must be a positive duration like 5m, got %q", cacheTTL)
	}
	cfg.ParcelCacheTTL = ttl

	// sslmode=disable: postgres อยู่ใน docker network เดียวกัน ไม่ได้ออก internet
	cfg.DatabaseURL = fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName,
	)

	return cfg, nil
}
