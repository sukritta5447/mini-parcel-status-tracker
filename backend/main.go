// ข้อมูลสำหรับ Swagger (swag อ่านไปสร้างไฟล์ใน docs/)
//
//	@title			Mini Parcel & Status Tracker API
//	@version		1.0
//	@description	API for creating parcels, listing them and updating their status.
//	@BasePath		/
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
	echoSwagger "github.com/swaggo/echo-swagger"

	_ "github.com/sukritta5447/mini-parcel-status-tracker/backend/docs"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/config"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/handler"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/repository"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/service"
)

func main() {
	// แยกเป็น run() เพื่อให้ defer (ปิด DB/Redis) ทำงานก่อนออกจากโปรแกรม
	if err := run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// cancel เมื่อกด Ctrl+C หรือ docker stop (SIGTERM)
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

	if err := repository.Migrate(ctx, db); err != nil {
		return err
	}
	if err := repository.Seed(ctx, db); err != nil {
		return err
	}

	parcelRepo := repository.NewParcelRepository(db)
	parcelCache := repository.NewParcelCache(redisClient, cfg.ParcelCacheTTL)
	parcelService := service.NewParcelService(parcelRepo, parcelCache)
	parcelHandler := handler.NewParcelHandler(parcelService)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover()) // panic แล้วตอบ 500 แทนที่ server จะล่ม

	healthHandler := handler.NewHealthHandler(db, redisClient)
	e.GET("/health", healthHandler.Check)
	parcelHandler.RegisterRoutes(e)

	e.GET("/swagger/*", echoSwagger.WrapHandler)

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

	// ให้ request ที่ค้างอยู่ทำให้เสร็จก่อนปิด (รอสูงสุด 10 วินาที)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return e.Shutdown(shutdownCtx)
}

func closeAndLog(name string, closeFn func() error) {
	if err := closeFn(); err != nil {
		log.Printf("close %s: %v", name, err)
	}
}
