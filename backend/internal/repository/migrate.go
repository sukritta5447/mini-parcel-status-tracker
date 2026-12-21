package repository

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
)

// ฝังไฟล์ .sql ไว้ใน binary จะได้ไม่ต้อง copy ไฟล์เข้า Docker image หรือลง tool migration เพิ่ม
//
//go:embed schema.sql
var schemaSQL string

//go:embed seed.sql
var seedSQL string

// Migrate สร้างตาราง (ถ้ายังไม่มี) ตอน backend เริ่มทำงาน
func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return fmt.Errorf("run schema migration: %w", err)
	}
	return nil
}

// Seed ใส่พัสดุตัวอย่าง 10 รายการ เพื่อไม่ให้หน้าเว็บว่างตอนเปิดครั้งแรก
// seed.sql ใส่ข้อมูลเฉพาะตอนตารางยังว่าง restart กี่รอบก็ไม่เพิ่มซ้ำ
func Seed(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, seedSQL); err != nil {
		return fmt.Errorf("seed sample parcels: %w", err)
	}
	return nil
}
