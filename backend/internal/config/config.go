// Package config อ่านค่า config ทั้งหมดจาก environment variables
// เหตุผล: ไม่ hardcode ค่าในโค้ด เปลี่ยน env ได้โดยไม่ต้อง build ใหม่
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config เก็บค่าที่ backend ต้องใช้ตอนเริ่มทำงาน
type Config struct {
	AppPort     string // port ที่ HTTP server ฟัง เช่น "8080"
	DatabaseURL string // connection string ของ PostgreSQL
	RedisAddr   string // host:port ของ Redis เช่น "redis:6379"
	// อายุของข้อมูลพัสดุใน Redis cache เช่น "5m" (5 นาที)
	ParcelCacheTTL time.Duration
}

// Load อ่าน env ที่จำเป็นทั้งหมด ถ้าขาดตัวไหนจะคืน error ที่บอกชื่อครบทุกตัว
// เหตุผล: ให้แอป "fail fast" ตอนเริ่ม ดีกว่าไปพังกลางทางตอนมี request เข้ามา
func Load() (Config, error) {
	var missing []string

	// getEnv ช่วยอ่าน env และจดชื่อที่หายไว้ จะได้ไม่ต้องเขียน if ซ้ำทุกตัว (DRY)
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

	// ParseDuration อ่านรูปแบบเวลาของ Go เช่น "30s", "5m", "1h"
	ttl, err := time.ParseDuration(cacheTTL)
	if err != nil || ttl <= 0 {
		return Config{}, fmt.Errorf("PARCEL_CACHE_TTL must be a positive duration like 5m, got %q", cacheTTL)
	}
	cfg.ParcelCacheTTL = ttl

	// sslmode=disable เพราะ postgres อยู่ใน docker network เดียวกัน ไม่ได้ออก internet
	cfg.DatabaseURL = fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName,
	)

	return cfg, nil
}
