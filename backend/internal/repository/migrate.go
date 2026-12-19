package repository

import (
	"context"
	"database/sql"
	_ "embed" // ต้อง import เพื่อใช้ //go:embed
	"fmt"
)

// go:embed ฝังไฟล์ schema.sql เข้าไปใน binary ตอน build
// เหตุผล: ไม่ต้อง copy ไฟล์ .sql ไปใน Docker image แยก และไม่ต้องลง tool migration เพิ่ม
//
//go:embed schema.sql
var schemaSQL string

// Migrate สร้างตาราง (ถ้ายังไม่มี) ตอน backend เริ่มทำงาน
func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return fmt.Errorf("run schema migration: %w", err)
	}
	return nil
}
