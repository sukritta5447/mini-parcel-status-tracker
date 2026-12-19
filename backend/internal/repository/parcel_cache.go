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

// ParcelCache เก็บข้อมูลพัสดุไว้ใน Redis เพื่อให้ GET /parcels/:id ไม่ต้องไปถาม Postgres ทุกครั้ง
//
// Redis เก็บข้อมูลแบบ key -> value ใน memory จึงอ่านเร็วกว่า Postgres มาก
// เราเก็บแบบ:  key = "parcel:42"  value = JSON ของพัสดุ id 42
type ParcelCache struct {
	client *redis.Client
	// ttl = อายุของข้อมูลใน cache หมดเวลาแล้ว Redis ลบให้เอง
	// เป็น "ตาข่ายกันพลาด": ถ้าลบ cache ไม่สำเร็จ ข้อมูลเก่าจะค้างอยู่ไม่เกิน ttl
	ttl time.Duration
}

func NewParcelCache(client *redis.Client, ttl time.Duration) *ParcelCache {
	return &ParcelCache{client: client, ttl: ttl}
}

// cacheKey ตั้งชื่อ key แบบมี prefix "parcel:" เพื่อไม่ให้ชนกับข้อมูลอื่นใน Redis
func cacheKey(id int64) string {
	return "parcel:" + strconv.FormatInt(id, 10)
}

// Get คืน (parcel, true, nil) ถ้าเจอใน cache
// คืน (_, false, nil) ถ้าไม่เจอ (cache miss) ซึ่งเป็นเรื่องปกติ ไม่ใช่ error
func (c *ParcelCache) Get(ctx context.Context, id int64) (model.Parcel, bool, error) {
	data, err := c.client.Get(ctx, cacheKey(id)).Bytes()
	// redis.Nil คือ "ไม่มี key นี้" go-redis ส่งมาเป็น error แต่เราถือว่าเป็น miss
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

// Set เก็บพัสดุลง cache พร้อมอายุ ttl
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

// Delete ลบพัสดุออกจาก cache (เรียกหลังเปลี่ยนสถานะ เพื่อไม่ให้ใครได้ข้อมูลเก่า)
func (c *ParcelCache) Delete(ctx context.Context, id int64) error {
	if err := c.client.Del(ctx, cacheKey(id)).Err(); err != nil {
		return fmt.Errorf("redis del %s: %w", cacheKey(id), err)
	}
	return nil
}
