package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/model"
)

// ParcelCache เก็บพัสดุใน Redis แบบ key "parcel:<id>" -> JSON ของพัสดุ
type ParcelCache struct {
	client *redis.Client
	// ถ้าลบ cache ไม่สำเร็จ ข้อมูลเก่าจะค้างอยู่ไม่เกิน ttl
	ttl time.Duration
}

func NewParcelCache(client *redis.Client, ttl time.Duration) *ParcelCache {
	return &ParcelCache{client: client, ttl: ttl}
}

// prefix "parcel:" กันไม่ให้ชนกับ key อื่นใน Redis
func cacheKey(id int64) string {
	return "parcel:" + strconv.FormatInt(id, 10)
}

// Get คืน found = false เมื่อไม่มีใน cache (cache miss ไม่ถือเป็น error)
func (c *ParcelCache) Get(ctx context.Context, id int64) (model.Parcel, bool, error) {
	data, err := c.client.Get(ctx, cacheKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return model.Parcel{}, false, nil
	}
	if err != nil {
		return model.Parcel{}, false, fmt.Errorf("redis get %s: %w", cacheKey(id), err)
	}

	var p model.Parcel
	if err := json.Unmarshal(data, &p); err != nil {
		return model.Parcel{}, false, fmt.Errorf("decode cached parcel %d: %w", id, err)
	}
	return p, true, nil
}

func (c *ParcelCache) Set(ctx context.Context, p model.Parcel) error {
	data, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("encode parcel %d: %w", p.ID, err)
	}
	if err := c.client.Set(ctx, cacheKey(p.ID), data, c.ttl).Err(); err != nil {
		return fmt.Errorf("redis set %s: %w", cacheKey(p.ID), err)
	}
	return nil
}

func (c *ParcelCache) Delete(ctx context.Context, id int64) error {
	if err := c.client.Del(ctx, cacheKey(id)).Err(); err != nil {
		return fmt.Errorf("redis del %s: %w", cacheKey(id), err)
	}
	return nil
}
