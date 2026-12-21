// Package handler รับ HTTP request และส่ง response (business logic อยู่ใน service)
package handler

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

// HealthHandler เช็คว่าต่อ PostgreSQL และ Redis ได้
// docker compose ใช้ endpoint นี้รอให้ backend พร้อมก่อนเปิด frontend
type HealthHandler struct {
	db    *sql.DB
	redis *redis.Client
}

func NewHealthHandler(db *sql.DB, redisClient *redis.Client) *HealthHandler {
	return &HealthHandler{db: db, redis: redisClient}
}

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

// Check จัดการ GET /health: ตอบ 200 ถ้าปกติ, 503 ถ้ามีตัวไหนต่อไม่ได้
func (h *HealthHandler) Check(c echo.Context) error {
	// timeout สั้นๆ เพื่อไม่ให้ health check ค้างนาน
	ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
	defer cancel()

	resp := healthResponse{Status: "ok", Database: "ok", Redis: "ok"}

	if err := h.db.PingContext(ctx); err != nil {
		resp.Status = "error"
		resp.Database = err.Error()
	}

	if err := h.redis.Ping(ctx).Err(); err != nil {
		resp.Status = "error"
		resp.Redis = err.Error()
	}

	if resp.Status != "ok" {
		return c.JSON(http.StatusServiceUnavailable, resp)
	}
	return c.JSON(http.StatusOK, resp)
}
