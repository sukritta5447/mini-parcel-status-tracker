// Package repository คือชั้นที่คุยกับที่เก็บข้อมูล (PostgreSQL และ Redis)
// ชั้นอื่น (service/handler) จะไม่เขียน SQL หรือคำสั่ง Redis เอง
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// import แบบ _ เพื่อ "ลงทะเบียน" driver ชื่อ "pgx" ให้ database/sql รู้จัก
	// เราใช้ database/sql (standard library) เป็นหลัก ส่วน pgx เป็นแค่ตัวเชื่อมกับ Postgres
	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewPostgres เปิด connection pool ไป PostgreSQL และ ping เพื่อเช็คว่าต่อได้จริง
func NewPostgres(ctx context.Context, databaseURL string) (*sql.DB, error) {
	// sql.Open ยังไม่ได้ต่อ DB จริง แค่เตรียม pool ไว้ จึงต้อง Ping ต่อ
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	// ตั้ง timeout กันไม่ให้แอปค้างรอ DB ตลอดไปตอนเริ่ม
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		// ปิด pool ก่อนคืน error จะได้ไม่มี resource ค้าง
		closeErr := db.Close()
		if closeErr != nil {
			return nil, fmt.Errorf("ping postgres: %w (close: %v)", err, closeErr)
		}
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return db, nil
}
