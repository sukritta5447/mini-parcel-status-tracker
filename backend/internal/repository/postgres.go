// Package repository คุยกับ PostgreSQL และ Redis
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// driver "pgx" สำหรับ database/sql
	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewPostgres เปิด connection pool และ ping เพราะ sql.Open ยังไม่ได้ต่อ DB จริง
func NewPostgres(ctx context.Context, databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		closeErr := db.Close()
		if closeErr != nil {
			return nil, fmt.Errorf("ping postgres: %w (close: %v)", err, closeErr)
		}
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return db, nil
}
