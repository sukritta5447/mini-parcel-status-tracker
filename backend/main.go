// จุดเริ่มต้นของ backend: โหลด config -> ต่อ DB/Redis -> ผูก route -> เปิด server
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/config"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/handler"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/repository"
)

func main() {
	// แยก logic ไปไว้ใน run() เพื่อให้คืน error ได้ตามปกติ
	// main() มีหน้าที่แค่ log แล้วออกด้วย exit code 1 เมื่อมีปัญหา
	if err := run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// ctx นี้จะถูก cancel เมื่อได้สัญญาณ Ctrl+C หรือ docker stop (SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := repository.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer closeAndLog("postgres", db.Close)

	redisClient, err := repository.NewRedis(ctx, cfg.RedisAddr)
	if err != nil {
		return err
	}
	defer closeAndLog("redis", redisClient.Close)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())  // log ทุก request ช่วย debug
	e.Use(middleware.Recover()) // ถ้าโค้ด panic จะตอบ 500 แทนที่ server จะล่ม

	healthHandler := handler.NewHealthHandler(db, redisClient)
	e.GET("/health", healthHandler.Check)

	// เปิด server ใน goroutine แยก เพื่อให้ main รอสัญญาณปิดได้
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("backend listening on :%s", cfg.AppPort)
		if err := e.Start(":" + cfg.AppPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Println("shutting down...")
	}

	// Graceful shutdown: ให้ request ที่กำลังทำอยู่ทำให้เสร็จก่อน (รอสูงสุด 10 วินาที)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return e.Shutdown(shutdownCtx)
}

// closeAndLog ปิด resource และ log error ถ้ามี (ไม่กลืน error เงียบๆ)
func closeAndLog(name string, closeFn func() error) {
	if err := closeFn(); err != nil {
		log.Printf("close %s: %v", name, err)
	}
}
