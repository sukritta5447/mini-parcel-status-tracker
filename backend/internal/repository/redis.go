package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// NewRedis สร้าง client ไป Redis และ ping เพื่อเช็คว่าต่อได้จริง
// Redis คือ database ที่เก็บข้อมูลใน memory อ่านเร็วมาก
// เราจะใช้เป็น cache ของ GET /parcels/:id ในขั้นถัดไป
func NewRedis(ctx context.Context, addr string) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{Addr: addr})

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Ping คืน *StatusCmd ต้องเรียก .Err() เพื่อดูว่า error ไหม
	if err := client.Ping(pingCtx).Err(); err != nil {
		closeErr := client.Close()
		if closeErr != nil {
			return nil, fmt.Errorf("ping redis: %w (close: %v)", err, closeErr)
		}
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return client, nil
}
