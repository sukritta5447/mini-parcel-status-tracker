// Package handler คือชั้นที่รับ HTTP request แปลงเป็นข้อมูล แล้วส่ง response กลับ
// ไม่ควรมี business logic อยู่ที่นี่ (logic อยู่ใน service)
package handler

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

// HealthHandler เช็คว่า backend ต่อ PostgreSQL และ Redis ได้
// docker compose ใช้ endpoint นี้ตัดสินว่า backend "พร้อม" หรือยัง
type HealthHandler struct {
	db    *sql.DB
	redis *redis.Client
}

func NewHealthHandler(db *sql.DB, redisClient *redis.Client) *HealthHandler {
	return &HealthHandler{db: db, redis: redisClient}
}

// healthResponse คือรูปแบบ JSON ที่ส่งกลับ
type healthResponse struct {
	Status   string `json:"status"`   // "ok" หรือ "error"
	Database string `json:"database"` // "ok" หรือข้อความ error
	Redis    string `json:"redis"`    // "ok" หรือข้อความ error
}

// Check จัดการ GET /health
// ตอบ 200 ถ้าทุกอย่างปกติ, 503 (Service Unavailable) ถ้ามีตัวไหนต่อไม่ได้
func (h *HealthHandler) Check(c echo.Context) error {
	// ใช้ context ของ request + timeout สั้นๆ เพื่อไม่ให้ health check ค้างนาน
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
